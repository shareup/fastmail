defmodule Fakemail.Server do
  @moduledoc false

  use GenServer

  @account_id "fakemail-account"
  @token "fakemail-token"
  @read_only_token "fakemail-read-only-token"
  @no_submission_token "fakemail-no-submission-token"
  @username "fakemail@example.test"
  @app_password "fakemail-app-password"
  @core "urn:ietf:params:jmap:core"
  @mail "urn:ietf:params:jmap:mail"
  @submission "urn:ietf:params:jmap:submission"
  @caldav "urn:ietf:params:xml:ns:caldav"
  @carddav "urn:ietf:params:xml:ns:carddav"
  @dav "DAV:"

  def start_link(opts) do
    GenServer.start_link(__MODULE__, opts, name: __MODULE__)
  end

  @impl true
  def init(opts) do
    port = Keyword.fetch!(opts, :port)

    {:ok, listen_socket} =
      :gen_tcp.listen(port, [
        :binary,
        active: false,
        packet: :raw,
        reuseaddr: true,
        ip: {127, 0, 0, 1}
      ])

    {:ok, actual_port} = :inet.port(listen_socket)
    base_url = "http://127.0.0.1:#{actual_port}"
    IO.puts("FAKEMAIL_URL=#{base_url}")

    Task.Supervisor.start_child(Fakemail.TaskSupervisor, fn -> accept_loop(listen_socket) end)

    {:ok, fresh_state(base_url) |> Map.put(:listen_socket, listen_socket)}
  end

  @impl true
  def handle_call({:request, request}, _from, state) do
    {response, state} =
      state
      |> journal(request)
      |> route(request)

    {:reply, response, state}
  end

  defp accept_loop(listen_socket) do
    case :gen_tcp.accept(listen_socket) do
      {:ok, socket} ->
        Task.Supervisor.start_child(Fakemail.TaskSupervisor, fn -> serve(socket) end)
        accept_loop(listen_socket)

      {:error, :closed} ->
        :ok

      {:error, _reason} ->
        accept_loop(listen_socket)
    end
  end

  defp serve(socket) do
    case read_request(socket) do
      {:ok, request} ->
        response = GenServer.call(__MODULE__, {:request, request}, 30_000)
        send_response(socket, response)

      {:error, _reason} ->
        :ok
    end
  after
    :gen_tcp.close(socket)
  end

  defp route(state, request) do
    cond do
      request.method == "POST" and request.path == "/fakemail/reset" ->
        {no_content(), reset_state(state)}

      request.method == "GET" and request.path == "/fakemail/journal" ->
        {json(200, state.journal), state}

      request.method == "GET" and request.path == "/jmap/session" ->
        with_bearer_auth(request, state, fn state ->
          {json(200, session(state, token_kind(request))), state}
        end)

      request.method == "POST" and request.path == "/jmap/api" ->
        with_bearer_auth(request, state, fn state -> handle_jmap_api(request, state) end)

      request.method == "POST" and request.path == "/jmap/upload/#{@account_id}" ->
        with_bearer_auth(request, state, fn state ->
          if token_kind(request) == :read_only do
            {text(403, "accountReadOnly"), state}
          else
            handle_upload(request, state)
          end
        end)

      request.method == "GET" and String.starts_with?(request.path, "/jmap/download/") ->
        with_bearer_auth(request, state, fn state -> handle_download(request, state) end)

      request.method == "GET" and request.path == "/.well-known/caldav" ->
        with_basic_auth(request, state, fn state ->
          {redirect("#{state.base_url}/dav/"), state}
        end)

      request.method == "GET" and request.path == "/.well-known/carddav" ->
        with_basic_auth(request, state, fn state ->
          {redirect("#{state.base_url}/dav/"), state}
        end)

      request.path == "/dav" or String.starts_with?(request.path, "/dav/") ->
        with_basic_auth(request, state, fn state -> handle_caldav(request, state) end)

      true ->
        {text(404, "not found"), state}
    end
  end

  defp with_bearer_auth(request, state, fun) do
    if token_kind(request) != nil do
      fun.(state)
    else
      {text(401, "unauthorized"), state}
    end
  end

  defp token_kind(request) do
    case Map.get(request.headers, "authorization") do
      "Bearer #{@token}" -> :normal
      "Bearer #{@read_only_token}" -> :read_only
      "Bearer #{@no_submission_token}" -> :no_submission
      _ -> nil
    end
  end

  defp with_basic_auth(request, state, fun) do
    if basic_authorized?(request) do
      fun.(state)
    else
      {text(401, "unauthorized", [{"www-authenticate", ~s(Basic realm="Fakemail")}]), state}
    end
  end

  defp basic_authorized?(request) do
    with "Basic " <> encoded <- Map.get(request.headers, "authorization", ""),
         {:ok, decoded} <- Base.decode64(encoded) do
      decoded == "#{@username}:#{@app_password}"
    else
      _ -> false
    end
  end

  defp handle_jmap_api(request, state) do
    with {:ok, payload} <- JSON.decode(request.body),
         :ok <- validate_jmap_envelope(payload),
         kind <- token_kind(request),
         :ok <- validate_using(payload["using"], payload["methodCalls"], kind) do
      {responses, state, _ctx} =
        Enum.reduce(
          payload["methodCalls"],
          {[], state, %{created: %{}, results: %{}, read_only: kind == :read_only}},
          fn call, {responses, state, ctx} ->
            {response, state, ctx} = handle_method_call(call, state, ctx)
            [name, args, call_id] = response
            ctx = put_in(ctx, [:results, call_id], %{"name" => name, "args" => args})
            {responses ++ [response], state, ctx}
          end
        )

      response = %{
        "methodResponses" => responses,
        "sessionState" => state.session_state
      }

      {json(200, response), state}
    else
      {:error, reason} ->
        {json(400, %{"type" => "invalidRequest", "detail" => inspect(reason)}), state}
    end
  end

  defp validate_jmap_envelope(%{"using" => using, "methodCalls" => calls})
       when is_list(using) and is_list(calls),
       do: :ok

  defp validate_jmap_envelope(_), do: {:error, :invalid_jmap_envelope}

  defp validate_using(using, method_calls, kind) do
    allowed =
      if kind == :no_submission do
        MapSet.new([@core, @mail])
      else
        MapSet.new([@core, @mail, @submission])
      end

    requested = MapSet.new(using)

    cond do
      not MapSet.subset?(requested, allowed) ->
        {:error, {:unsupported_capabilities, using}}

      not MapSet.member?(requested, @core) ->
        {:error, :missing_core_capability}

      not MapSet.member?(requested, @mail) ->
        {:error, :missing_mail_capability}

      uses_submission_method?(method_calls) and not MapSet.member?(requested, @submission) ->
        {:error, :missing_submission_capability}

      kind == :no_submission and MapSet.member?(requested, @submission) ->
        {:error, :missing_submission_capability}

      true ->
        :ok
    end
  end

  defp uses_submission_method?(method_calls) do
    Enum.any?(method_calls, fn
      ["EmailSubmission/set", _, _] -> true
      ["Identity/get", _, _] -> true
      _ -> false
    end)
  end

  defp handle_method_call([method, args, call_id], state, ctx)
       when is_binary(method) and is_map(args) and is_binary(call_id) do
    cond do
      Map.get(args, "accountId") not in [nil, @account_id] ->
        {jmap_error(call_id, "accountNotFound", "Fakemail only exposes #{@account_id}"), state,
         ctx}

      ctx.read_only and
          method in ["Mailbox/set", "Email/set", "Email/import", "EmailSubmission/set"] ->
        {jmap_error(call_id, "accountReadOnly", "account is read-only"), state, ctx}

      method == "Mailbox/get" ->
        {mailbox_get(args, call_id, state), state, ctx}

      method == "Mailbox/set" ->
        {response_args, state} = mailbox_set(args, state)
        {["Mailbox/set", response_args, call_id], state, ctx}

      method == "Email/query" ->
        response_args = email_query(args, state)
        {["Email/query", response_args, call_id], state, ctx}

      method == "Email/get" ->
        response_args = email_get(args, state, ctx)
        {["Email/get", response_args, call_id], state, ctx}

      method == "Email/set" ->
        {response_args, state} = email_set(args, state)
        ctx = remember_created(ctx, call_id, response_args["created"])
        {["Email/set", response_args, call_id], state, ctx}

      method == "Email/import" ->
        {response_args, state} = email_import(args, state)
        {["Email/import", response_args, call_id], state, ctx}

      method == "Identity/get" ->
        {identity_get(args, call_id, state), state, ctx}

      method == "EmailSubmission/set" ->
        {response_args, state} = email_submission_set(args, state, ctx)
        {["EmailSubmission/set", response_args, call_id], state, ctx}

      true ->
        {jmap_error(call_id, "unknownMethod", "Fakemail does not implement #{method}"), state,
         ctx}
    end
  end

  defp handle_method_call(_call, state, ctx) do
    {["error", %{"type" => "invalidArguments", "description" => "malformed method call"}, "bad"],
     state, ctx}
  end

  defp jmap_error(call_id, type, description) do
    ["error", %{"type" => type, "description" => description}, call_id]
  end

  defp remember_created(ctx, _call_id, nil), do: ctx

  defp remember_created(ctx, call_id, created) when is_map(created) do
    created_ids =
      Map.new(created, fn {creation_id, object} ->
        {creation_id, object["id"]}
      end)

    put_in(ctx, [:created, call_id], created_ids)
  end

  defp mailbox_get(args, call_id, state) do
    ids = Map.get(args, "ids")

    mailboxes =
      state.mailbox_order
      |> Enum.map(&state.mailboxes[&1])
      |> Enum.filter(fn mailbox -> ids == nil or mailbox["id"] in ids end)
      |> Enum.map(&mailbox_json(&1, state))
      |> Enum.map(&filter_properties(&1, args["properties"]))

    not_found =
      case ids do
        nil -> []
        ids -> Enum.reject(ids, &Map.has_key?(state.mailboxes, &1))
      end

    [
      "Mailbox/get",
      %{
        "accountId" => @account_id,
        "state" => state.mailbox_state,
        "list" => mailboxes,
        "notFound" => not_found
      },
      call_id
    ]
  end

  defp mailbox_set(args, state) do
    old_state = state.mailbox_state
    {created, state} = create_mailboxes(Map.get(args, "create", %{}), state)
    {updated, not_updated, state} = update_mailboxes(Map.get(args, "update", %{}), state)
    {destroyed, not_destroyed, state} = destroy_mailboxes(Map.get(args, "destroy", []), state)
    state = bump_mailbox_state(state)

    response =
      %{
        "accountId" => @account_id,
        "oldState" => old_state,
        "newState" => state.mailbox_state,
        "created" => empty_to_nil(created),
        "updated" => empty_to_nil(Map.new(updated, &{&1, nil})),
        "destroyed" => destroyed,
        "notCreated" => nil,
        "notUpdated" => empty_to_nil(not_updated),
        "notDestroyed" => empty_to_nil(not_destroyed)
      }
      |> drop_nil_values()

    {response, state}
  end

  defp create_mailboxes(create, state) when is_map(create) do
    Enum.reduce(create, {%{}, state}, fn {creation_id, attrs}, {created, state} ->
      id = "mb-custom-#{state.next_mailbox}"
      name = String.trim(to_string(Map.get(attrs, "name", "")))

      mailbox = %{
        "id" => id,
        "name" => name,
        "parentId" => Map.get(attrs, "parentId"),
        "role" => nil,
        "sortOrder" => 100 + state.next_mailbox,
        "isSubscribed" => true
      }

      state = %{
        state
        | mailboxes: Map.put(state.mailboxes, id, mailbox),
          mailbox_order: state.mailbox_order ++ [id],
          next_mailbox: state.next_mailbox + 1
      }

      {Map.put(created, creation_id, %{"id" => id}), state}
    end)
  end

  defp create_mailboxes(_, state), do: {%{}, state}

  defp update_mailboxes(update, state) when is_map(update) do
    Enum.reduce(update, {[], %{}, state}, fn {id, patch}, {updated, not_updated, state} ->
      case state.mailboxes[id] do
        nil ->
          {updated, Map.put(not_updated, id, set_error("notFound", "mailbox not found")), state}

        mailbox ->
          mailbox =
            if is_map(patch) and is_binary(patch["name"]) do
              %{mailbox | "name" => patch["name"]}
            else
              mailbox
            end

          {updated ++ [id], not_updated,
           %{state | mailboxes: Map.put(state.mailboxes, id, mailbox)}}
      end
    end)
  end

  defp update_mailboxes(_, state), do: {[], %{}, state}

  defp destroy_mailboxes(ids, state) when is_list(ids) do
    Enum.reduce(ids, {[], %{}, state}, fn id, {destroyed, not_destroyed, state} ->
      if Map.has_key?(state.mailboxes, id) do
        emails =
          Map.new(state.emails, fn {email_id, email} ->
            mailbox_ids = Map.delete(email["mailboxIds"] || %{}, id)
            {email_id, %{email | "mailboxIds" => mailbox_ids}}
          end)

        state = %{
          state
          | mailboxes: Map.delete(state.mailboxes, id),
            mailbox_order: Enum.reject(state.mailbox_order, &(&1 == id)),
            emails: emails
        }

        {destroyed ++ [id], not_destroyed, state}
      else
        {destroyed, Map.put(not_destroyed, id, set_error("notFound", "mailbox not found")), state}
      end
    end)
  end

  defp destroy_mailboxes(_, state), do: {[], %{}, state}

  defp email_query(args, state) do
    filter = Map.get(args, "filter", %{})
    sort = Map.get(args, "sort", [%{"property" => "receivedAt", "isAscending" => false}])
    position = Map.get(args, "position", 0)
    limit = Map.get(args, "limit")

    ids =
      state.email_order
      |> Enum.map(&state.emails[&1])
      |> Enum.filter(&matches_email_filter?(&1, filter))
      |> sort_emails(sort)
      |> Enum.map(& &1["id"])

    total = length(ids)
    ids = Enum.drop(ids, position)
    ids = if is_integer(limit) and limit >= 0, do: Enum.take(ids, limit), else: ids

    %{
      "accountId" => @account_id,
      "queryState" => state.email_state,
      "canCalculateChanges" => false,
      "position" => position,
      "ids" => ids,
      "total" => total
    }
  end

  defp email_get(args, state, ctx) do
    ids = resolve_ids_arg(args, state, ctx)

    emails =
      ids
      |> Enum.filter(&Map.has_key?(state.emails, &1))
      |> Enum.map(&state.emails[&1])
      |> Enum.map(&filter_properties(&1, args["properties"]))

    %{
      "accountId" => @account_id,
      "state" => state.email_state,
      "list" => emails,
      "notFound" => Enum.reject(ids, &Map.has_key?(state.emails, &1))
    }
  end

  defp resolve_ids_arg(args, state, ctx) do
    cond do
      is_list(args["ids"]) ->
        args["ids"]

      is_map(args["#ids"]) ->
        ref = args["#ids"]
        result = get_in(ctx, [:results, ref["resultOf"], "args"])
        get_in(result || %{}, ["ids"]) || []

      true ->
        state.email_order
    end
  end

  defp email_set(args, state) do
    old_state = state.email_state
    {created, not_created, state} = create_emails(Map.get(args, "create", %{}), state)
    {updated, not_updated, state} = update_emails(Map.get(args, "update", %{}), state)
    {destroyed, not_destroyed, state} = destroy_emails(Map.get(args, "destroy", []), state)
    state = bump_email_state(state)

    response =
      %{
        "accountId" => @account_id,
        "oldState" => old_state,
        "newState" => state.email_state,
        "created" => empty_to_nil(created),
        "updated" => empty_to_nil(Map.new(updated, &{&1, nil})),
        "destroyed" => destroyed,
        "notCreated" => empty_to_nil(not_created),
        "notUpdated" => empty_to_nil(not_updated),
        "notDestroyed" => empty_to_nil(not_destroyed)
      }
      |> drop_nil_values()

    {response, state}
  end

  defp create_emails(create, state) when is_map(create) do
    Enum.reduce(create, {%{}, %{}, state}, fn {creation_id, attrs},
                                              {created, not_created, state} ->
      if valid_email_create?(attrs) do
        {email, state} = build_created_email(attrs, state)
        id = email["id"]

        state = %{
          state
          | emails: Map.put(state.emails, id, email),
            email_order: [id | state.email_order]
        }

        {Map.put(created, creation_id, created_email_summary(email)), not_created, state}
      else
        {created,
         Map.put(
           not_created,
           creation_id,
           set_error("invalidProperties", "invalid email create object")
         ), state}
      end
    end)
  end

  defp create_emails(_, state), do: {%{}, %{}, state}

  defp valid_email_create?(attrs), do: is_map(attrs)

  defp build_created_email(attrs, state) do
    id = "email-#{state.next_email}"
    now = "2026-05-06T12:#{pad2(rem(state.next_email, 60))}:00Z"
    body_values = Map.get(attrs, "bodyValues", %{}) || %{}
    attachments = normalize_attachments(Map.get(attrs, "attachments", []), id)
    text_body = normalize_body_parts(Map.get(attrs, "textBody", []), body_values, id)
    preview = preview_from_body_values(body_values)

    email = %{
      "id" => id,
      "blobId" => "blob-#{id}",
      "threadId" => "thread-#{id}",
      "mailboxIds" => Map.get(attrs, "mailboxIds", %{"mb-drafts" => true}),
      "keywords" => Map.get(attrs, "keywords", %{"$seen" => true, "$draft" => true}),
      "size" => map_size(body_values) + Enum.reduce(attachments, 0, &(&1["size"] + &2)),
      "receivedAt" => now,
      "sentAt" => nil,
      "messageId" => ["<#{id}@fakemail.example.test>"],
      "inReplyTo" => Map.get(attrs, "inReplyTo", []),
      "references" => Map.get(attrs, "references", []),
      "subject" => Map.get(attrs, "subject", ""),
      "from" => Map.get(attrs, "from", []),
      "to" => Map.get(attrs, "to", []),
      "cc" => Map.get(attrs, "cc", []),
      "bcc" => Map.get(attrs, "bcc", []),
      "replyTo" => Map.get(attrs, "replyTo", []),
      "hasAttachment" => attachments != [],
      "preview" => preview,
      "bodyValues" => body_values,
      "textBody" => text_body,
      "htmlBody" => [],
      "attachments" => attachments
    }

    {email, %{state | next_email: state.next_email + 1}}
  end

  defp normalize_body_parts(parts, body_values, email_id) when is_list(parts) do
    Enum.map(parts, fn part ->
      part_id = Map.get(part, "partId", "body")
      value = get_in(body_values, [part_id, "value"]) || ""

      %{
        "partId" => part_id,
        "blobId" => "blob-#{email_id}-#{part_id}",
        "size" => byte_size(value),
        "name" => nil,
        "type" => Map.get(part, "type", "text/plain"),
        "charset" => "utf-8"
      }
    end)
  end

  defp normalize_body_parts(_, _, _), do: []

  defp normalize_attachments(attachments, email_id) when is_list(attachments) do
    attachments
    |> Enum.with_index(1)
    |> Enum.map(fn {att, index} ->
      %{
        "partId" => Map.get(att, "partId", "att-#{email_id}-#{index}"),
        "blobId" => Map.get(att, "blobId"),
        "size" => Map.get(att, "size", 0),
        "name" => Map.get(att, "name"),
        "type" => Map.get(att, "type", "application/octet-stream"),
        "charset" => nil
      }
    end)
  end

  defp normalize_attachments(_, _), do: []

  defp update_emails(update, state) when is_map(update) do
    Enum.reduce(update, {[], %{}, state}, fn {id, patch}, {updated, not_updated, state} ->
      case state.emails[id] do
        nil ->
          {updated, Map.put(not_updated, id, set_error("notFound", "email not found")), state}

        email ->
          email = apply_email_patch(email, patch)
          {updated ++ [id], not_updated, %{state | emails: Map.put(state.emails, id, email)}}
      end
    end)
  end

  defp update_emails(_, state), do: {[], %{}, state}

  defp apply_email_patch(email, patch) when is_map(patch) do
    Enum.reduce(patch, email, fn
      {"mailboxIds", mailbox_ids}, email when is_map(mailbox_ids) ->
        %{email | "mailboxIds" => mailbox_ids}

      {"mailboxIds/" <> mailbox_id, value}, email ->
        mailbox_ids = email["mailboxIds"] || %{}

        mailbox_ids =
          if value in [nil, false],
            do: Map.delete(mailbox_ids, mailbox_id),
            else: Map.put(mailbox_ids, mailbox_id, true)

        %{email | "mailboxIds" => mailbox_ids}

      {"keywords/" <> keyword, value}, email ->
        keywords = email["keywords"] || %{}

        keywords =
          if value in [nil, false],
            do: Map.delete(keywords, keyword),
            else: Map.put(keywords, keyword, true)

        %{email | "keywords" => keywords}

      {_key, _value}, email ->
        email
    end)
  end

  defp apply_email_patch(email, _), do: email

  defp destroy_emails(ids, state) when is_list(ids) do
    Enum.reduce(ids, {[], %{}, state}, fn id, {destroyed, not_destroyed, state} ->
      if Map.has_key?(state.emails, id) do
        state = %{
          state
          | emails: Map.delete(state.emails, id),
            email_order: Enum.reject(state.email_order, &(&1 == id))
        }

        {destroyed ++ [id], not_destroyed, state}
      else
        {destroyed, Map.put(not_destroyed, id, set_error("notFound", "email not found")), state}
      end
    end)
  end

  defp destroy_emails(_, state), do: {[], %{}, state}

  defp email_import(args, state) do
    old_state = state.email_state

    {created, not_created, state} =
      Enum.reduce(Map.get(args, "emails", %{}), {%{}, %{}, state}, fn {creation_id, import},
                                                                      {created, not_created,
                                                                       state} ->
        case state.blobs[import["blobId"]] do
          nil ->
            {created,
             Map.put(not_created, creation_id, set_error("blobNotFound", "blob not found")),
             state}

          blob ->
            {email, state} = build_imported_email(import, blob, state)
            id = email["id"]

            state = %{
              state
              | emails: Map.put(state.emails, id, email),
                email_order: [id | state.email_order]
            }

            {Map.put(created, creation_id, created_email_summary(email)), not_created, state}
        end
      end)

    state = bump_email_state(state)

    response =
      %{
        "accountId" => @account_id,
        "oldState" => old_state,
        "newState" => state.email_state,
        "created" => empty_to_nil(created),
        "notCreated" => empty_to_nil(not_created)
      }
      |> drop_nil_values()

    {response, state}
  end

  defp build_imported_email(import, blob, state) do
    id = "email-#{state.next_email}"
    raw = blob.data
    subject = header(raw, "Subject") || "Imported message"
    from = parse_address(header(raw, "From") || "sender@example.test")
    to = parse_address(header(raw, "To") || @username)
    body = body_from_message(raw)

    email = %{
      "id" => id,
      "blobId" => import["blobId"],
      "threadId" => "thread-#{id}",
      "mailboxIds" => import["mailboxIds"] || %{"mb-inbox" => true},
      "keywords" => import["keywords"] || %{"$seen" => true},
      "size" => byte_size(raw),
      "receivedAt" => "2026-05-06T13:00:00Z",
      "sentAt" => nil,
      "messageId" => ["<#{id}@fakemail.example.test>"],
      "inReplyTo" => [],
      "references" => [],
      "subject" => subject,
      "from" => [from],
      "to" => [to],
      "cc" => [],
      "bcc" => [],
      "replyTo" => [],
      "hasAttachment" => false,
      "preview" => String.slice(body, 0, 120),
      "bodyValues" => %{
        "text" => %{"value" => body, "isEncodingProblem" => false, "isTruncated" => false}
      },
      "textBody" => [
        %{
          "partId" => "text",
          "blobId" => import["blobId"],
          "size" => byte_size(body),
          "name" => nil,
          "type" => "text/plain",
          "charset" => "utf-8"
        }
      ],
      "htmlBody" => [],
      "attachments" => []
    }

    {email, %{state | next_email: state.next_email + 1}}
  end

  defp identity_get(_args, call_id, state) do
    [
      "Identity/get",
      %{
        "accountId" => @account_id,
        "state" => state.identity_state,
        "list" => Map.values(state.identities),
        "notFound" => []
      },
      call_id
    ]
  end

  defp email_submission_set(args, state, ctx) do
    old_state = state.submission_state

    {created, not_created, state} =
      Enum.reduce(Map.get(args, "create", %{}), {%{}, %{}, state}, fn {creation_id, submission},
                                                                      {created, not_created,
                                                                       state} ->
        email_id = resolve_email_id(submission["emailId"], ctx)

        cond do
          email_id == nil or not Map.has_key?(state.emails, email_id) ->
            {created, Map.put(not_created, creation_id, set_error("notFound", "email not found")),
             state}

          not Map.has_key?(state.identities, submission["identityId"]) ->
            {created,
             Map.put(
               not_created,
               creation_id,
               set_error("invalidProperties", "identity not found")
             ), state}

          true ->
            submission_id = "submission-#{state.next_submission}"

            state =
              apply_on_success_update_email(
                args["onSuccessUpdateEmail"],
                creation_id,
                email_id,
                state
              )

            submission_response = %{
              "id" => submission_id,
              "emailId" => email_id,
              "threadId" => state.emails[email_id]["threadId"],
              "identityId" => submission["identityId"]
            }

            {Map.put(created, creation_id, submission_response), not_created,
             %{state | next_submission: state.next_submission + 1}}
        end
      end)

    state = bump_submission_state(state)

    response =
      %{
        "accountId" => @account_id,
        "oldState" => old_state,
        "newState" => state.submission_state,
        "created" => empty_to_nil(created),
        "notCreated" => empty_to_nil(not_created)
      }
      |> drop_nil_values()

    {response, state}
  end

  defp resolve_email_id("#" <> creation_id, ctx) do
    ctx.created
    |> Map.values()
    |> Enum.find_value(&Map.get(&1, creation_id))
  end

  defp resolve_email_id(email_id, _ctx), do: email_id

  defp apply_on_success_update_email(nil, _creation_id, _email_id, state), do: state

  defp apply_on_success_update_email(updates, creation_id, email_id, state)
       when is_map(updates) do
    patch = updates["##{creation_id}"] || updates[creation_id] || %{}
    email = state.emails[email_id] || %{}
    email = apply_email_patch(email, patch)
    sent_at = "2026-05-06T12:30:00Z"
    email = %{email | "sentAt" => sent_at, "receivedAt" => sent_at}
    %{state | emails: Map.put(state.emails, email_id, email)}
  end

  defp apply_on_success_update_email(_, _, _, state), do: state

  defp handle_upload(request, state) do
    blob_id = "blob-upload-#{state.next_blob}"
    content_type = Map.get(request.headers, "content-type", "application/octet-stream")

    blob = %{
      data: request.body,
      type: content_type,
      name: blob_id,
      size: byte_size(request.body)
    }

    state = %{state | blobs: Map.put(state.blobs, blob_id, blob), next_blob: state.next_blob + 1}

    response = %{
      "accountId" => @account_id,
      "blobId" => blob_id,
      "type" => content_type,
      "size" => byte_size(request.body)
    }

    {json(201, response), state}
  end

  defp handle_download(request, state) do
    parts = String.split(request.path, "/", trim: true)

    case parts do
      ["jmap", "download", @account_id, blob_id | _name_parts] ->
        case state.blobs[blob_id] do
          nil ->
            {text(404, "blob not found"), state}

          blob ->
            {response(200, blob.type, blob.data), state}
        end

      ["jmap", "download", _bad_account | _] ->
        {text(404, "account not found"), state}

      _ ->
        {text(400, "malformed download path"), state}
    end
  end

  defp handle_caldav(request, state) do
    cond do
      invalid_resource_path?(request.path) ->
        {text(400, "invalid resource path"), state}

      request.method == "OPTIONS" ->
        {response(200, "text/plain", "", [
           {"dav", "1, 3, calendar-access, addressbook"},
           {"allow", "OPTIONS, PROPFIND, REPORT, GET, PUT, DELETE, MKCALENDAR, MKCOL, PROPPATCH"}
         ]), state}

      request.method == "PROPFIND" ->
        handle_propfind(request, state)

      request.method == "REPORT" ->
        handle_report(request, state)

      request.method == "GET" ->
        handle_dav_get(request, state)

      request.method == "PUT" ->
        handle_dav_put(request, state)

      request.method == "DELETE" ->
        handle_dav_delete(request, state)

      request.method == "MKCALENDAR" ->
        handle_mkcalendar(request, state)

      request.method == "MKCOL" ->
        handle_mkcol(request, state)

      request.method == "PROPPATCH" ->
        handle_proppatch(request, state)

      true ->
        {text(405, "method not allowed"), state}
    end
  end

  defp handle_propfind(request, state) do
    with :ok <- validate_xml(request.body, ["propfind"]) do
      path = ensure_trailing_slash(request.path)
      depth = Map.get(request.headers, "depth", "0")

      cond do
        path == "/dav/" ->
          {xml(207, multistatus([prop_response(path, current_user_principal_prop())])), state}

        path == "/dav/principals/#{@username}/" ->
          {xml(
             207,
             multistatus([
               prop_response(path, calendar_home_set_prop() <> addressbook_home_set_prop())
             ])
           ), state}

        path == "/dav/calendars/#{@username}/" and depth in ["1", "infinity"] ->
          responses =
            [prop_response(path, resource_collection_prop())] ++
              Enum.map(state.calendar_order, fn cal_path ->
                calendar = state.calendars[cal_path]
                prop_response(cal_path, calendar_props(calendar))
              end)

          {xml(207, multistatus(responses)), state}

        path == "/dav/addressbooks/#{@username}/" and depth in ["1", "infinity"] ->
          responses =
            [prop_response(path, resource_collection_prop())] ++
              Enum.map(state.address_book_order, fn book_path ->
                book = state.address_books[book_path]
                prop_response(book_path, addressbook_props(book))
              end)

          {xml(207, multistatus(responses)), state}

        Map.has_key?(state.calendars, path) ->
          {xml(207, multistatus([prop_response(path, calendar_props(state.calendars[path]))])),
           state}

        Map.has_key?(state.address_books, path) ->
          {xml(
             207,
             multistatus([prop_response(path, addressbook_props(state.address_books[path]))])
           ), state}

        true ->
          {text(404, "not found"), state}
      end
    else
      {:error, reason} -> {text(400, "malformed XML: #{inspect(reason)}"), state}
    end
  end

  defp handle_report(request, state) do
    with :ok <-
           validate_xml(request.body, [
             "calendar-query",
             "calendar-multiget",
             "addressbook-query",
             "addressbook-multiget"
           ]) do
      path = ensure_trailing_slash(request.path)

      cond do
        Map.has_key?(state.calendars, path) ->
          calendar = state.calendars[path]
          filters = report_filters(request.body)

          responses =
            calendar.objects
            |> Map.values()
            |> Enum.filter(&matches_calendar_object?(&1, filters))
            |> Enum.map(&calendar_object_response/1)

          {xml(207, multistatus(responses)), state}

        Map.has_key?(state.address_books, path) ->
          book = state.address_books[path]
          filters = addressbook_report_filters(request.body)

          responses =
            book.objects
            |> Map.values()
            |> Enum.filter(&matches_address_object?(&1, filters))
            |> Enum.map(&address_object_response/1)

          {xml(207, multistatus(responses)), state}

        true ->
          {text(404, "collection not found"), state}
      end
    else
      {:error, reason} -> {text(400, "malformed XML: #{inspect(reason)}"), state}
    end
  end

  defp handle_dav_get(request, state) do
    case find_calendar_object(state, request.path) do
      nil ->
        case find_address_object(state, request.path) do
          nil ->
            {text(404, "DAV object not found"), state}

          object ->
            headers = [
              {"etag", ~s("#{object.etag}")},
              {"last-modified", object.last_modified}
            ]

            {response(200, "text/vcard", object.data, headers), state}
        end

      object ->
        headers = [
          {"etag", ~s("#{object.etag}")},
          {"last-modified", object.last_modified}
        ]

        {response(200, "text/calendar", object.data, headers), state}
    end
  end

  defp handle_dav_put(request, state) do
    cond do
      calendar_for_object_path(state, request.path) != nil ->
        handle_calendar_put(request, state)

      address_book_for_object_path(state, request.path) != nil ->
        handle_address_put(request, state)

      true ->
        {text(404, "collection not found"), state}
    end
  end

  defp handle_calendar_put(request, state) do
    with :ok <- validate_calendar_data(request.body),
         {cal_path, calendar} when not is_nil(calendar) <-
           calendar_for_object_path(state, request.path) do
      object = calendar_object(request.path, request.body, state.next_etag)
      existed? = Map.has_key?(calendar.objects, request.path)
      calendar = %{calendar | objects: Map.put(calendar.objects, request.path, object)}

      state = %{
        state
        | calendars: Map.put(state.calendars, cal_path, calendar),
          next_etag: state.next_etag + 1
      }

      status = if existed?, do: 204, else: 201

      {response(status, "text/plain", "", [
         {"etag", ~s("#{object.etag}")},
         {"location", request.path}
       ]), state}
    else
      {:error, reason} -> {text(400, "invalid iCalendar data: #{inspect(reason)}"), state}
      nil -> {text(404, "calendar not found"), state}
    end
  end

  defp handle_address_put(request, state) do
    with :ok <- validate_vcard_data(request.body),
         {book_path, book} when not is_nil(book) <-
           address_book_for_object_path(state, request.path) do
      object = address_object(request.path, request.body, state.next_etag)
      existed? = Map.has_key?(book.objects, request.path)
      book = %{book | objects: Map.put(book.objects, request.path, object)}

      state = %{
        state
        | address_books: Map.put(state.address_books, book_path, book),
          next_etag: state.next_etag + 1
      }

      status = if existed?, do: 204, else: 201

      {response(status, "text/plain", "", [
         {"etag", ~s("#{object.etag}")},
         {"location", request.path}
       ]), state}
    else
      {:error, reason} -> {text(400, "invalid vCard data: #{inspect(reason)}"), state}
      nil -> {text(404, "address book not found"), state}
    end
  end

  defp handle_dav_delete(request, state) do
    path = ensure_trailing_slash(request.path)

    cond do
      Map.has_key?(state.calendars, path) ->
        state = %{
          state
          | calendars: Map.delete(state.calendars, path),
            calendar_order: Enum.reject(state.calendar_order, &(&1 == path))
        }

        {no_content(), state}

      Map.has_key?(state.address_books, path) ->
        state = %{
          state
          | address_books: Map.delete(state.address_books, path),
            address_book_order: Enum.reject(state.address_book_order, &(&1 == path))
        }

        {no_content(), state}

      true ->
        case calendar_for_object_path(state, request.path) do
          {cal_path, calendar} ->
            calendar = %{calendar | objects: Map.delete(calendar.objects, request.path)}
            {no_content(), %{state | calendars: Map.put(state.calendars, cal_path, calendar)}}

          nil ->
            case address_book_for_object_path(state, request.path) do
              {book_path, book} ->
                book = %{book | objects: Map.delete(book.objects, request.path)}

                {no_content(),
                 %{state | address_books: Map.put(state.address_books, book_path, book)}}

              nil ->
                {text(404, "not found"), state}
            end
        end
    end
  end

  defp handle_mkcalendar(request, state) do
    with :ok <- validate_xml(request.body, ["mkcalendar"]),
         display_name when display_name != "" <- xml_text(request.body, "displayname") do
      path = ensure_trailing_slash(request.path)

      if Map.has_key?(state.calendars, path) do
        {text(405, "calendar already exists"), state}
      else
        calendar = %{
          path: path,
          name: display_name,
          description: "",
          components: ["VEVENT", "VTODO"],
          objects: %{}
        }

        state = %{
          state
          | calendars: Map.put(state.calendars, path, calendar),
            calendar_order: state.calendar_order ++ [path]
        }

        {response(201, "text/plain", ""), state}
      end
    else
      {:error, reason} -> {text(400, "malformed XML: #{inspect(reason)}"), state}
      _ -> {text(400, "displayname is required"), state}
    end
  end

  defp handle_mkcol(request, state) do
    with :ok <- validate_xml(request.body, ["mkcol"]),
         display_name when display_name != "" <- xml_text(request.body, "displayname") do
      path = ensure_trailing_slash(request.path)

      cond do
        not String.starts_with?(path, "/dav/addressbooks/#{@username}/") ->
          {text(403, "address book creation not allowed"), state}

        Map.has_key?(state.address_books, path) ->
          {text(405, "address book already exists"), state}

        true ->
          book = %{
            path: path,
            name: display_name,
            description: xml_text(request.body, "addressbook-description"),
            objects: %{}
          }

          state = %{
            state
            | address_books: Map.put(state.address_books, path, book),
              address_book_order: state.address_book_order ++ [path]
          }

          {response(201, "text/plain", ""), state}
      end
    else
      {:error, reason} -> {text(400, "malformed XML: #{inspect(reason)}"), state}
      _ -> {text(400, "displayname is required"), state}
    end
  end

  defp handle_proppatch(request, state) do
    with :ok <- validate_xml(request.body, ["propertyupdate"]),
         display_name when display_name != "" <- xml_text(request.body, "displayname") do
      path = ensure_trailing_slash(request.path)

      cond do
        Map.has_key?(state.calendars, path) ->
          calendar = %{state.calendars[path] | name: display_name}
          state = %{state | calendars: Map.put(state.calendars, path, calendar)}
          props = "<D:displayname>#{xml_escape(display_name)}</D:displayname>"
          {xml(207, multistatus([prop_response(path, props)])), state}

        Map.has_key?(state.address_books, path) ->
          book = %{state.address_books[path] | name: display_name}
          state = %{state | address_books: Map.put(state.address_books, path, book)}
          props = "<D:displayname>#{xml_escape(display_name)}</D:displayname>"
          {xml(207, multistatus([prop_response(path, props)])), state}

        true ->
          {text(404, "collection not found"), state}
      end
    else
      {:error, reason} -> {text(400, "malformed XML: #{inspect(reason)}"), state}
      _ -> {text(400, "displayname is required"), state}
    end
  end

  defp session(state, kind) do
    capabilities =
      %{
        @core => %{
          "maxSizeUpload" => 50_000_000,
          "maxConcurrentUpload" => 4,
          "maxSizeRequest" => 10_000_000,
          "maxConcurrentRequests" => 4,
          "maxCallsInRequest" => 64,
          "maxObjectsInGet" => 500,
          "maxObjectsInSet" => 500,
          "collationAlgorithms" => ["i;unicode-casemap"]
        },
        @mail => %{
          "maxMailboxesPerEmail" => nil,
          "maxMailboxDepth" => nil,
          "maxSizeMailboxName" => 200,
          "maxSizeAttachmentsPerEmail" => 50_000_000,
          "emailQuerySortOptions" => ["receivedAt", "sentAt", "size", "from", "to", "subject"],
          "mayCreateTopLevelMailbox" => true
        }
      }
      |> maybe_put_submission(kind)

    account_capabilities = %{@mail => %{}} |> maybe_put_submission(kind)
    primary_accounts = %{@mail => @account_id} |> maybe_put_submission_account(kind)

    %{
      "capabilities" => capabilities,
      "accounts" => %{
        @account_id => %{
          "name" => "Fakemail",
          "isPersonal" => true,
          "isReadOnly" => kind == :read_only,
          "accountCapabilities" => account_capabilities
        }
      },
      "primaryAccounts" => primary_accounts,
      "username" => @username,
      "apiUrl" => "#{state.base_url}/jmap/api",
      "downloadUrl" => "#{state.base_url}/jmap/download/{accountId}/{blobId}/{name}?type={type}",
      "uploadUrl" => "#{state.base_url}/jmap/upload/{accountId}",
      "eventSourceUrl" =>
        "#{state.base_url}/jmap/eventsource/?types={types}&closeafter={closeafter}&ping={ping}",
      "state" => state.session_state
    }
  end

  defp maybe_put_submission(map, :no_submission), do: map
  defp maybe_put_submission(map, _kind), do: Map.put(map, @submission, %{})

  defp maybe_put_submission_account(map, :no_submission), do: map
  defp maybe_put_submission_account(map, _kind), do: Map.put(map, @submission, @account_id)

  defp fresh_state(base_url) do
    state = %{
      base_url: base_url,
      session_state: "fakemail-session-1",
      mailbox_state: "fakemail-mailboxes-1",
      email_state: "fakemail-emails-1",
      identity_state: "fakemail-identities-1",
      submission_state: "fakemail-submissions-1",
      next_mailbox: 1,
      next_email: 100,
      next_blob: 1,
      next_submission: 1,
      next_etag: 10,
      next_contact: 100,
      journal: [],
      mailboxes: seed_mailboxes(),
      mailbox_order: ["mb-inbox", "mb-drafts", "mb-sent", "mb-trash", "mb-archive", "mb-empty"],
      blobs: seed_blobs(),
      emails: seed_emails(),
      email_order: [
        "email-4",
        "email-1",
        "email-2",
        "email-3",
        "email-html-only",
        "email-multi-attach"
      ],
      identities: seed_identities(),
      calendars: seed_calendars(),
      calendar_order: [
        "/dav/calendars/#{@username}/personal/",
        "/dav/calendars/#{@username}/tasks/"
      ],
      address_books: seed_address_books(),
      address_book_order: [
        "/dav/addressbooks/#{@username}/contacts/",
        "/dav/addressbooks/#{@username}/empty/"
      ]
    }

    state
  end

  defp reset_state(state) do
    fresh_state(state.base_url)
    |> Map.put(:listen_socket, state.listen_socket)
  end

  defp seed_mailboxes do
    Map.new(
      [
        mailbox("mb-inbox", "Inbox", "inbox", 1),
        mailbox("mb-drafts", "Drafts", "drafts", 2),
        mailbox("mb-sent", "Sent", "sent", 3),
        mailbox("mb-trash", "Trash", "trash", 4),
        mailbox("mb-archive", "Archive", "archive", 5),
        mailbox("mb-empty", "Empty Folder", nil, 6)
      ],
      &{&1["id"], &1}
    )
  end

  defp mailbox(id, name, role, sort_order) do
    %{
      "id" => id,
      "name" => name,
      "parentId" => nil,
      "role" => role,
      "sortOrder" => sort_order,
      "isSubscribed" => true
    }
  end

  defp seed_blobs do
    %{
      "blob-report" => %{
        data: "fake pdf attachment\n",
        type: "application/pdf",
        name: "report.pdf",
        size: byte_size("fake pdf attachment\n")
      },
      "blob-notes" => %{
        data: "meeting notes attachment\n",
        type: "text/plain",
        name: "notes.txt",
        size: byte_size("meeting notes attachment\n")
      },
      "blob-html-only" => %{
        data: "<h1>HTML only announcement</h1>",
        type: "text/html",
        name: "html-only.html",
        size: byte_size("<h1>HTML only announcement</h1>")
      }
    }
  end

  defp seed_emails do
    report_text = "Quarterly report attached.\nPlease review before Friday."
    html_text = "<p>Quarterly report attached.</p>"

    %{
      "email-1" =>
        email(%{
          "id" => "email-1",
          "threadId" => "thread-1",
          "mailboxIds" => %{"mb-inbox" => true},
          "keywords" => %{"$flagged" => true},
          "subject" => "Quarterly report",
          "from" => [%{"name" => "Alice Example", "email" => "alice@example.test"}],
          "to" => [%{"name" => "Fakemail User", "email" => @username}],
          "cc" => [%{"email" => "team@example.test"}],
          "receivedAt" => "2026-05-05T10:00:00Z",
          "sentAt" => "2026-05-05T09:55:00Z",
          "preview" => "Quarterly report attached.",
          "bodyValues" => %{
            "text-1" => %{
              "value" => report_text,
              "isEncodingProblem" => false,
              "isTruncated" => false
            },
            "html-1" => %{
              "value" => html_text,
              "isEncodingProblem" => false,
              "isTruncated" => false
            }
          },
          "textBody" => [
            %{
              "partId" => "text-1",
              "blobId" => "blob-text-email-1",
              "size" => byte_size(report_text),
              "name" => nil,
              "type" => "text/plain",
              "charset" => "utf-8"
            }
          ],
          "htmlBody" => [
            %{
              "partId" => "html-1",
              "blobId" => "blob-html-email-1",
              "size" => byte_size(html_text),
              "name" => nil,
              "type" => "text/html",
              "charset" => "utf-8"
            }
          ],
          "attachments" => [
            %{
              "partId" => "att-1",
              "blobId" => "blob-report",
              "size" => byte_size("fake pdf attachment\n"),
              "name" => "report.pdf",
              "type" => "application/pdf",
              "charset" => nil
            }
          ]
        }),
      "email-2" =>
        email(%{
          "id" => "email-2",
          "threadId" => "thread-2",
          "mailboxIds" => %{"mb-inbox" => true},
          "keywords" => %{"$seen" => true},
          "subject" => "Lunch plans",
          "from" => [%{"name" => "Bob Example", "email" => "bob@example.test"}],
          "to" => [%{"email" => @username}],
          "receivedAt" => "2026-05-04T12:00:00Z",
          "sentAt" => "2026-05-04T11:59:00Z",
          "preview" => "Are you free for lunch?",
          "bodyValues" => %{
            "text-1" => %{
              "value" => "Are you free for lunch tomorrow?",
              "isEncodingProblem" => false,
              "isTruncated" => false
            }
          },
          "textBody" => [
            %{
              "partId" => "text-1",
              "blobId" => "blob-text-email-2",
              "size" => 33,
              "name" => nil,
              "type" => "text/plain",
              "charset" => "utf-8"
            }
          ],
          "htmlBody" => [],
          "attachments" => []
        }),
      "email-3" =>
        email(%{
          "id" => "email-3",
          "threadId" => "thread-3",
          "mailboxIds" => %{"mb-archive" => true},
          "keywords" => %{"$seen" => true},
          "subject" => "Archived invoice",
          "from" => [%{"email" => "billing@example.test"}],
          "to" => [%{"email" => @username}],
          "bcc" => [%{"email" => "archive@example.test"}],
          "receivedAt" => "2026-04-30T08:00:00Z",
          "sentAt" => "2026-04-30T08:00:00Z",
          "preview" => "Invoice archived for context.",
          "bodyValues" => %{
            "text-1" => %{
              "value" => "Invoice archived for context.",
              "isEncodingProblem" => false,
              "isTruncated" => false
            }
          },
          "textBody" => [
            %{
              "partId" => "text-1",
              "blobId" => "blob-text-email-3",
              "size" => 29,
              "name" => nil,
              "type" => "text/plain",
              "charset" => "utf-8"
            }
          ],
          "htmlBody" => [],
          "attachments" => []
        }),
      "email-4" =>
        email(%{
          "id" => "email-4",
          "threadId" => "thread-4",
          "mailboxIds" => %{"mb-inbox" => true},
          "keywords" => %{},
          "subject" => "Team meeting notes",
          "from" => [%{"name" => "Carol Example", "email" => "someone@example.com"}],
          "to" => [%{"email" => @username}],
          "receivedAt" => "2026-05-06T15:00:00Z",
          "sentAt" => "2026-05-06T14:59:00Z",
          "preview" => "Meeting agenda and notes for the team.",
          "bodyValues" => %{
            "text-1" => %{
              "value" => "Meeting agenda and notes for the team.",
              "isEncodingProblem" => false,
              "isTruncated" => false
            }
          },
          "textBody" => [
            %{
              "partId" => "text-1",
              "blobId" => "blob-text-email-4",
              "size" => 38,
              "name" => nil,
              "type" => "text/plain",
              "charset" => "utf-8"
            }
          ],
          "htmlBody" => [],
          "attachments" => []
        }),
      "email-html-only" =>
        email(%{
          "id" => "email-html-only",
          "threadId" => "thread-html-only",
          "mailboxIds" => %{"mb-archive" => true},
          "keywords" => %{"$seen" => true},
          "subject" => "HTML only announcement",
          "from" => [%{"email" => "html@example.test"}],
          "to" => [%{"email" => @username}],
          "receivedAt" => "2026-05-03T08:00:00Z",
          "sentAt" => "2026-05-03T08:00:00Z",
          "preview" => "HTML only announcement",
          "bodyValues" => %{
            "html-1" => %{
              "value" => "<h1>HTML only announcement</h1>",
              "isEncodingProblem" => false,
              "isTruncated" => false
            }
          },
          "textBody" => [],
          "htmlBody" => [
            %{
              "partId" => "html-1",
              "blobId" => "blob-html-only",
              "size" => byte_size("<h1>HTML only announcement</h1>"),
              "name" => nil,
              "type" => "text/html",
              "charset" => "utf-8"
            }
          ],
          "attachments" => []
        }),
      "email-multi-attach" =>
        email(%{
          "id" => "email-multi-attach",
          "threadId" => "thread-multi-attach",
          "mailboxIds" => %{"mb-archive" => true},
          "keywords" => %{"$seen" => true},
          "subject" => "Multiple attachments",
          "from" => [%{"email" => "files@example.test"}],
          "to" => [%{"email" => @username}],
          "receivedAt" => "2026-05-02T08:00:00Z",
          "sentAt" => "2026-05-02T08:00:00Z",
          "preview" => "Two files attached.",
          "bodyValues" => %{
            "text-1" => %{
              "value" => "Two files attached.",
              "isEncodingProblem" => false,
              "isTruncated" => false
            }
          },
          "textBody" => [
            %{
              "partId" => "text-1",
              "blobId" => "blob-text-email-multi",
              "size" => 19,
              "name" => nil,
              "type" => "text/plain",
              "charset" => "utf-8"
            }
          ],
          "htmlBody" => [],
          "attachments" => [
            %{
              "partId" => "att-1",
              "blobId" => "blob-report",
              "size" => byte_size("fake pdf attachment\n"),
              "name" => "report.pdf",
              "type" => "application/pdf",
              "charset" => nil
            },
            %{
              "partId" => "att-2",
              "blobId" => "blob-notes",
              "size" => byte_size("meeting notes attachment\n"),
              "name" => "notes.txt",
              "type" => "text/plain",
              "charset" => nil
            }
          ]
        })
    }
  end

  defp email(attrs) do
    Map.merge(
      %{
        "blobId" => "blob-#{attrs["id"]}",
        "size" => 1024,
        "messageId" => ["<#{attrs["id"]}@fakemail.example.test>"],
        "inReplyTo" => [],
        "references" => [],
        "cc" => [],
        "bcc" => [],
        "replyTo" => [],
        "hasAttachment" => attrs["attachments"] != [],
        "bodyValues" => %{},
        "textBody" => [],
        "htmlBody" => [],
        "attachments" => []
      },
      attrs
    )
  end

  defp seed_identities do
    %{
      "identity-main" => %{
        "id" => "identity-main",
        "name" => "Fakemail User",
        "email" => @username,
        "replyTo" => [],
        "bcc" => [],
        "textSignature" => "Regards,\nFakemail",
        "htmlSignature" => "<p>Regards,<br>Fakemail</p>",
        "mayDelete" => false
      }
    }
  end

  defp seed_calendars do
    personal_path = "/dav/calendars/#{@username}/personal/"
    tasks_path = "/dav/calendars/#{@username}/tasks/"

    personal_event =
      calendar_object(
        personal_path <> "event-standup.ics",
        """
        BEGIN:VCALENDAR
        VERSION:2.0
        PRODID:-//Fakemail//Integration Tests//EN
        BEGIN:VEVENT
        UID:event-standup
        DTSTAMP:20260501T000000Z
        DTSTART:20260507T090000Z
        DTEND:20260507T093000Z
        SUMMARY:Daily standup
        DESCRIPTION:Discuss work in progress.
        LOCATION:Video room
        STATUS:CONFIRMED
        ORGANIZER:mailto:organizer@example.test
        ATTENDEE:mailto:alice@example.test
        END:VEVENT
        END:VCALENDAR
        """,
        1
      )

    todo =
      calendar_object(
        tasks_path <> "todo-review.ics",
        """
        BEGIN:VCALENDAR
        VERSION:2.0
        PRODID:-//Fakemail//Integration Tests//EN
        BEGIN:VTODO
        UID:todo-review
        DTSTAMP:20260501T000000Z
        SUMMARY:Review launch checklist
        DESCRIPTION:Check every item before launch.
        LOCATION:Desk
        DTSTART:20260506T090000Z
        DUE:20260508T170000Z
        STATUS:NEEDS-ACTION
        PRIORITY:5
        PERCENT-COMPLETE:10
        CATEGORIES:work,launch
        END:VTODO
        END:VCALENDAR
        """,
        2
      )

    completed_todo =
      calendar_object(
        tasks_path <> "todo-completed.ics",
        """
        BEGIN:VCALENDAR
        VERSION:2.0
        PRODID:-//Fakemail//Integration Tests//EN
        BEGIN:VTODO
        UID:todo-completed
        DTSTAMP:20260501T000000Z
        SUMMARY:Completed fixture todo
        DUE:20260509T170000Z
        STATUS:COMPLETED
        COMPLETED:20260502T120000Z
        PERCENT-COMPLETE:100
        END:VTODO
        END:VCALENDAR
        """,
        3
      )

    cancelled_todo =
      calendar_object(
        tasks_path <> "todo-cancelled.ics",
        """
        BEGIN:VCALENDAR
        VERSION:2.0
        PRODID:-//Fakemail//Integration Tests//EN
        BEGIN:VTODO
        UID:todo-cancelled
        DTSTAMP:20260501T000000Z
        SUMMARY:Cancelled fixture todo
        DUE:20260510T170000Z
        STATUS:CANCELLED
        PERCENT-COMPLETE:0
        END:VTODO
        END:VCALENDAR
        """,
        4
      )

    %{
      personal_path => %{
        path: personal_path,
        name: "Personal",
        description: "Personal calendar",
        components: ["VEVENT"],
        objects: %{personal_event.path => personal_event}
      },
      tasks_path => %{
        path: tasks_path,
        name: "Tasks",
        description: "Todo calendar",
        components: ["VTODO"],
        objects: %{
          todo.path => todo,
          completed_todo.path => completed_todo,
          cancelled_todo.path => cancelled_todo
        }
      }
    }
  end

  defp seed_address_books do
    contacts_path = "/dav/addressbooks/#{@username}/contacts/"
    empty_path = "/dav/addressbooks/#{@username}/empty/"

    alice =
      address_object(
        contacts_path <> "contact-alice.vcf",
        """
        BEGIN:VCARD
        VERSION:4.0
        UID:contact-alice
        FN:Alice Example
        N:Example;Alice;;;
        EMAIL:alice@example.test
        TEL:+1-555-0100
        ORG:Example Co
        TITLE:Director
        NOTE:Primary contact fixture.
        END:VCARD
        """,
        5
      )

    multi =
      address_object(
        contacts_path <> "contact-multi.vcf",
        """
        BEGIN:VCARD
        VERSION:4.0
        UID:contact-multi
        FN:Casey Multi
        N:Multi;Casey;;;
        EMAIL:casey@example.test
        EMAIL:casey.work@example.test
        TEL:+1-555-0101
        TEL:+1-555-0102
        ORG:Example Co
        TITLE:Support Lead
        END:VCARD
        """,
        6
      )

    special =
      address_object(
        contacts_path <> "contact-special.vcf",
        """
        BEGIN:VCARD
        VERSION:4.0
        UID:contact-special
        FN:A. Example Jr.
        N:Example;A.;;;Jr.
        EMAIL:a.special+tag@example.test
        TEL:+1-555-0199
        NOTE:Contains punctuation and plus-address fixture data.
        END:VCARD
        """,
        7
      )

    %{
      contacts_path => %{
        path: contacts_path,
        name: "Contacts",
        description: "Default address book",
        objects: %{
          alice.path => alice,
          multi.path => multi,
          special.path => special
        }
      },
      empty_path => %{
        path: empty_path,
        name: "Empty Contacts",
        description: "Empty address book",
        objects: %{}
      }
    }
  end

  defp mailbox_json(mailbox, state) do
    id = mailbox["id"]

    emails =
      state.emails |> Map.values() |> Enum.filter(&Map.get(&1["mailboxIds"] || %{}, id, false))

    unread =
      Enum.count(emails, fn email -> not Map.get(email["keywords"] || %{}, "$seen", false) end)

    mailbox
    |> Map.put("totalEmails", length(emails))
    |> Map.put("unreadEmails", unread)
    |> Map.put("totalThreads", length(emails))
    |> Map.put("unreadThreads", unread)
  end

  defp matches_email_filter?(email, filter) when filter in [nil, %{}], do: email != nil

  defp matches_email_filter?(email, %{"operator" => "AND", "conditions" => conditions}) do
    Enum.all?(conditions, &matches_email_filter?(email, &1))
  end

  defp matches_email_filter?(email, filter) when is_map(filter) do
    Enum.all?(filter, fn
      {"inMailbox", mailbox_id} ->
        Map.get(email["mailboxIds"] || %{}, mailbox_id, false)

      {"from", value} ->
        address_list_contains?(email["from"], value)

      {"to", value} ->
        address_list_contains?(email["to"], value)

      {"cc", value} ->
        address_list_contains?(email["cc"], value)

      {"bcc", value} ->
        address_list_contains?(email["bcc"], value)

      {"subject", value} ->
        contains_ci?(email["subject"], value)

      {"text", value} ->
        contains_ci?(email["preview"], value) or contains_ci?(all_body_text(email), value)

      {"after", value} ->
        email["receivedAt"] >= value

      {"before", value} ->
        email["receivedAt"] <= value

      {"hasAttachment", value} ->
        email["hasAttachment"] == value

      {"hasKeyword", keyword} ->
        Map.get(email["keywords"] || %{}, keyword, false)

      {"notKeyword", keyword} ->
        not Map.get(email["keywords"] || %{}, keyword, false)

      {"operator", _} ->
        true

      {"conditions", _} ->
        true

      {_key, _value} ->
        true
    end)
  end

  defp matches_email_filter?(_email, _filter), do: true

  defp sort_emails(emails, []), do: emails

  defp sort_emails(emails, [sort | _]) do
    property = Map.get(sort, "property", "receivedAt")
    sorted = Enum.sort_by(emails, &Map.get(&1, property, ""))

    if Map.get(sort, "isAscending", false), do: sorted, else: Enum.reverse(sorted)
  end

  defp all_body_text(email) do
    (email["bodyValues"] || %{})
    |> Map.values()
    |> Enum.map_join("\n", &Map.get(&1, "value", ""))
  end

  defp address_list_contains?(addresses, value) do
    Enum.any?(addresses || [], fn address ->
      contains_ci?(address["email"], value) or contains_ci?(address["name"], value)
    end)
  end

  defp contains_ci?(nil, _value), do: false

  defp contains_ci?(text, value) do
    String.contains?(String.downcase(to_string(text)), String.downcase(to_string(value)))
  end

  defp filter_properties(map, nil), do: map

  defp filter_properties(map, properties) when is_list(properties) do
    filtered =
      map
      |> Enum.filter(fn {key, _value} -> key in properties end)
      |> Map.new()

    if Map.has_key?(map, "id"), do: Map.put_new(filtered, "id", map["id"]), else: filtered
  end

  defp filter_properties(map, _), do: map

  defp created_email_summary(email) do
    %{
      "id" => email["id"],
      "blobId" => email["blobId"],
      "threadId" => email["threadId"],
      "size" => email["size"]
    }
  end

  defp set_error(type, description), do: %{"type" => type, "description" => description}

  defp empty_to_nil(map) when map == %{}, do: nil
  defp empty_to_nil(value), do: value

  defp drop_nil_values(map) do
    map
    |> Enum.reject(fn {_key, value} -> is_nil(value) end)
    |> Map.new()
  end

  defp bump_mailbox_state(state),
    do: %{state | mailbox_state: increment_state(state.mailbox_state)}

  defp bump_email_state(state), do: %{state | email_state: increment_state(state.email_state)}

  defp bump_submission_state(state),
    do: %{state | submission_state: increment_state(state.submission_state)}

  defp increment_state(state) do
    case Regex.run(~r/^(.*-)(\d+)$/, state) do
      [_, prefix, n] -> prefix <> Integer.to_string(String.to_integer(n) + 1)
      _ -> state <> "-1"
    end
  end

  defp preview_from_body_values(body_values) do
    body_values
    |> Map.values()
    |> Enum.find_value("", &Map.get(&1, "value"))
    |> String.slice(0, 120)
  end

  defp header(raw, name) do
    regex = Regex.compile!("^#{Regex.escape(name)}:\\s*(.+)$", "im")

    case Regex.run(regex, raw) do
      [_, value] -> String.trim(value)
      _ -> nil
    end
  end

  defp body_from_message(raw) do
    case Regex.split(~r/\r?\n\r?\n/, raw, parts: 2) do
      [_headers, body] -> body
      _ -> ""
    end
  end

  defp parse_address(value) do
    case Regex.run(~r/^(.*?)<([^>]+)>$/, String.trim(value)) do
      [_, name, email] -> %{"name" => String.trim(name), "email" => String.trim(email)}
      _ -> %{"email" => String.trim(value)}
    end
  end

  defp calendar_for_object_path(state, path) do
    state.calendars
    |> Enum.sort_by(fn {cal_path, _calendar} -> byte_size(cal_path) end, :desc)
    |> Enum.find(fn {cal_path, _calendar} ->
      String.starts_with?(path, cal_path) and path != cal_path
    end)
  end

  defp address_book_for_object_path(state, path) do
    state.address_books
    |> Enum.sort_by(fn {book_path, _book} -> byte_size(book_path) end, :desc)
    |> Enum.find(fn {book_path, _book} ->
      String.starts_with?(path, book_path) and path != book_path
    end)
  end

  defp find_calendar_object(state, path) do
    case calendar_for_object_path(state, path) do
      nil -> nil
      {_cal_path, calendar} -> calendar.objects[path]
    end
  end

  defp find_address_object(state, path) do
    case address_book_for_object_path(state, path) do
      nil -> nil
      {_book_path, book} -> book.objects[path]
    end
  end

  defp calendar_object(path, data, etag_n) do
    %{
      path: path,
      data: normalize_ics(data),
      component: component_from_ics(data),
      etag: "fakemail-etag-#{etag_n}",
      last_modified: "Wed, 06 May 2026 12:00:00 GMT"
    }
  end

  defp address_object(path, data, etag_n) do
    %{
      path: path,
      data: normalize_vcf(data),
      etag: "fakemail-etag-#{etag_n}",
      last_modified: "Wed, 06 May 2026 12:00:00 GMT"
    }
  end

  defp component_from_ics(data) do
    cond do
      String.contains?(data, "BEGIN:VEVENT") -> "VEVENT"
      String.contains?(data, "BEGIN:VTODO") -> "VTODO"
      true -> "UNKNOWN"
    end
  end

  defp validate_calendar_data(body) do
    cond do
      not String.contains?(body, "BEGIN:VCALENDAR") ->
        {:error, :missing_vcalendar}

      not (String.contains?(body, "BEGIN:VEVENT") or String.contains?(body, "BEGIN:VTODO")) ->
        {:error, :missing_calendar_component}

      true ->
        :ok
    end
  end

  defp validate_vcard_data(body) do
    cond do
      not String.contains?(body, "BEGIN:VCARD") ->
        {:error, :missing_vcard}

      not String.contains?(body, "END:VCARD") ->
        {:error, :missing_vcard_end}

      not Regex.match?(~r/^FN(?:;[^:]*)?:.+$/m, body) ->
        {:error, :missing_fn}

      true ->
        :ok
    end
  end

  defp report_filters(body) do
    %{
      component: report_component(body),
      uid: prop_text_match(body, "UID"),
      summary: prop_text_match(body, "SUMMARY"),
      location: prop_text_match(body, "LOCATION"),
      status: prop_text_match(body, "STATUS"),
      start: time_range_attr(body, "start"),
      end: time_range_attr(body, "end")
    }
  end

  defp addressbook_report_filters(body) do
    %{
      uid: prop_text_match(body, "UID"),
      fn: prop_text_match(body, "FN"),
      email: prop_text_match(body, "EMAIL"),
      tel: prop_text_match(body, "TEL")
    }
  end

  defp report_component(body) do
    cond do
      String.contains?(body, ~s(name="VEVENT")) -> "VEVENT"
      String.contains?(body, ~s(name="VTODO")) -> "VTODO"
      true -> nil
    end
  end

  defp prop_text_match(body, prop) do
    pattern =
      "<(?:\\w+:)?prop-filter[^>]*name=\"#{prop}\"[^>]*>.*?<(?:\\w+:)?text-match[^>]*>(.*?)</(?:\\w+:)?text-match>"

    regex = Regex.compile!(pattern, "s")

    case Regex.run(regex, body) do
      [_, value] -> xml_unescape(value)
      _ -> nil
    end
  end

  defp time_range_attr(body, attr) do
    case Regex.run(~r/<(?:\w+:)?time-range[^>]*#{attr}="([^"]+)"/, body) do
      [_, value] -> parse_caldav_time(value)
      _ -> nil
    end
  end

  defp matches_calendar_object?(object, filters) do
    component_ok = is_nil(filters.component) or object.component == filters.component

    component_ok and
      prop_match?(object.data, "UID", filters.uid) and
      prop_match?(object.data, "SUMMARY", filters.summary) and
      prop_match?(object.data, "LOCATION", filters.location) and
      prop_match?(object.data, "STATUS", filters.status) and
      time_range_match?(object.data, object.component, filters.start, filters.end)
  end

  defp matches_address_object?(object, filters) do
    prop_match?(object.data, "UID", filters.uid) and
      prop_match?(object.data, "FN", filters.fn) and
      prop_match?(object.data, "EMAIL", filters.email) and
      prop_match?(object.data, "TEL", filters.tel)
  end

  defp prop_match?(_data, _prop, nil), do: true

  defp prop_match?(data, prop, expected) do
    data
    |> ical_prop(prop)
    |> contains_ci?(expected)
  end

  defp time_range_match?(_data, _component, nil, nil), do: true

  defp time_range_match?(data, "VTODO", start_range, end_range) do
    due = ical_prop(data, "DUE") |> parse_ical_time()
    compare_range(due, due, start_range, end_range)
  end

  defp time_range_match?(data, _component, start_range, end_range) do
    start_time = ical_prop(data, "DTSTART") |> parse_ical_time()
    end_time = ical_prop(data, "DTEND") |> parse_ical_time()
    compare_range(start_time, end_time || start_time, start_range, end_range)
  end

  defp compare_range(nil, _end_time, _start_range, _end_range), do: true

  defp compare_range(start_time, end_time, start_range, end_range) do
    starts_before_range_end = is_nil(end_range) or DateTime.compare(start_time, end_range) == :lt

    ends_after_range_start =
      is_nil(start_range) or DateTime.compare(end_time, start_range) in [:gt, :eq]

    starts_before_range_end and ends_after_range_start
  end

  defp ical_prop(data, prop) do
    case Regex.run(~r/^#{prop}(?:;[^:]*)?:(.+)$/m, data) do
      [_, value] -> String.trim(value)
      _ -> nil
    end
  end

  defp parse_ical_time(nil), do: nil

  defp parse_ical_time(value) do
    cond do
      Regex.match?(~r/^\d{8}T\d{6}Z$/, value) ->
        {:ok, naive} =
          NaiveDateTime.new(
            String.slice(value, 0, 4) |> String.to_integer(),
            String.slice(value, 4, 2) |> String.to_integer(),
            String.slice(value, 6, 2) |> String.to_integer(),
            String.slice(value, 9, 2) |> String.to_integer(),
            String.slice(value, 11, 2) |> String.to_integer(),
            String.slice(value, 13, 2) |> String.to_integer()
          )

        DateTime.from_naive!(naive, "Etc/UTC")

      Regex.match?(~r/^\d{8}$/, value) ->
        {:ok, naive} =
          NaiveDateTime.new(
            String.slice(value, 0, 4) |> String.to_integer(),
            String.slice(value, 4, 2) |> String.to_integer(),
            String.slice(value, 6, 2) |> String.to_integer(),
            0,
            0,
            0
          )

        DateTime.from_naive!(naive, "Etc/UTC")

      true ->
        nil
    end
  end

  defp parse_caldav_time(nil), do: nil

  defp parse_caldav_time(value) do
    parse_ical_time(value)
  end

  defp calendar_object_response(object) do
    props = """
    <C:calendar-data>#{xml_escape(object.data)}</C:calendar-data>
    <D:getetag>&quot;#{xml_escape(object.etag)}&quot;</D:getetag>
    <D:getlastmodified>#{object.last_modified}</D:getlastmodified>
    <D:getcontentlength>#{byte_size(object.data)}</D:getcontentlength>
    """

    prop_response(object.path, props)
  end

  defp address_object_response(object) do
    props = """
    <CARD:address-data>#{xml_escape(object.data)}</CARD:address-data>
    <D:getetag>&quot;#{xml_escape(object.etag)}&quot;</D:getetag>
    <D:getlastmodified>#{object.last_modified}</D:getlastmodified>
    <D:getcontentlength>#{byte_size(object.data)}</D:getcontentlength>
    """

    prop_response(object.path, props)
  end

  defp current_user_principal_prop do
    "<D:current-user-principal><D:href>/dav/principals/#{@username}/</D:href></D:current-user-principal>"
  end

  defp calendar_home_set_prop do
    "<C:calendar-home-set><D:href>/dav/calendars/#{@username}/</D:href></C:calendar-home-set>"
  end

  defp addressbook_home_set_prop do
    "<CARD:addressbook-home-set><D:href>/dav/addressbooks/#{@username}/</D:href></CARD:addressbook-home-set>"
  end

  defp resource_collection_prop do
    "<D:resourcetype><D:collection/></D:resourcetype>"
  end

  defp calendar_props(calendar) do
    comps =
      calendar.components
      |> Enum.map_join("", fn comp -> ~s(<C:comp name="#{comp}"/>) end)

    """
    <D:resourcetype><D:collection/><C:calendar/></D:resourcetype>
    <D:displayname>#{xml_escape(calendar.name)}</D:displayname>
    <C:calendar-description>#{xml_escape(calendar.description)}</C:calendar-description>
    <C:max-resource-size>50000000</C:max-resource-size>
    <C:supported-calendar-component-set>#{comps}</C:supported-calendar-component-set>
    """
  end

  defp addressbook_props(book) do
    """
    <D:resourcetype><D:collection/><CARD:addressbook/></D:resourcetype>
    <D:displayname>#{xml_escape(book.name)}</D:displayname>
    <CARD:addressbook-description>#{xml_escape(book.description)}</CARD:addressbook-description>
    <CARD:max-resource-size>50000000</CARD:max-resource-size>
    <CARD:supported-address-data>
      <CARD:address-data-type content-type="text/vcard" version="4.0"/>
      <CARD:address-data-type content-type="text/vcard" version="3.0"/>
    </CARD:supported-address-data>
    """
  end

  defp prop_response(path, props) do
    """
    <D:response>
      <D:href>#{xml_escape(path)}</D:href>
      <D:propstat>
        <D:prop>
          #{props}
        </D:prop>
        <D:status>HTTP/1.1 200 OK</D:status>
      </D:propstat>
    </D:response>
    """
  end

  defp multistatus(responses) do
    """
    <?xml version="1.0" encoding="utf-8"?>
    <D:multistatus xmlns:D="#{@dav}" xmlns:C="#{@caldav}" xmlns:CARD="#{@carddav}">
    #{Enum.join(responses, "\n")}
    </D:multistatus>
    """
  end

  defp validate_xml("", _expected_roots), do: {:error, :empty_body}

  defp validate_xml(body, expected_roots) do
    with root when not is_nil(root) <- xml_root(body),
         true <- root in expected_roots do
      try do
        :xmerl_scan.string(String.to_charlist(body), quiet: true)
        :ok
      catch
        _kind, reason -> {:error, {:malformed_xml, reason}}
      end
    else
      nil -> {:error, :missing_xml_root}
      false -> {:error, {:unexpected_xml_root, xml_root(body), expected_roots}}
    end
  end

  defp xml_root(body) do
    case Regex.run(~r/<(?!\?)(?:[A-Za-z_][\w.-]*:)?([A-Za-z_][\w.-]*)(?:\s|>|\/>)/, body) do
      [_, root] -> root
      _ -> nil
    end
  end

  defp xml_text(body, name) do
    regex = Regex.compile!("<(?:\\w+:)?#{name}[^>]*>(.*?)</(?:\\w+:)?#{name}>", "s")

    case Regex.run(regex, body) do
      [_, text] -> text |> String.trim() |> xml_unescape()
      _ -> ""
    end
  end

  defp xml_escape(value) do
    value
    |> to_string()
    |> String.replace("&", "&amp;")
    |> String.replace("<", "&lt;")
    |> String.replace(">", "&gt;")
    |> String.replace("\"", "&quot;")
    |> String.replace("'", "&apos;")
  end

  defp xml_unescape(value) do
    value
    |> String.replace("&lt;", "<")
    |> String.replace("&gt;", ">")
    |> String.replace("&quot;", "\"")
    |> String.replace("&apos;", "'")
    |> String.replace("&amp;", "&")
  end

  defp invalid_resource_path?(path) do
    String.contains?(path, ["..", "%", "?", "#"])
  end

  defp ensure_trailing_slash(path) do
    if String.ends_with?(path, "/"), do: path, else: path <> "/"
  end

  defp normalize_ics(data) do
    data
    |> String.trim()
    |> String.replace("\r\n", "\n")
    |> Kernel.<>("\n")
  end

  defp normalize_vcf(data) do
    data
    |> String.trim()
    |> String.replace("\r\n", "\n")
    |> Kernel.<>("\n")
  end

  defp journal(state, request) do
    entry = %{
      "method" => request.method,
      "path" => request.path,
      "query" => request.query,
      "auth" => auth_kind(request)
    }

    %{state | journal: state.journal ++ [entry]}
  end

  defp auth_kind(request) do
    case Map.get(request.headers, "authorization", "") do
      "Bearer " <> _ -> "bearer"
      "Basic " <> _ -> "basic"
      _ -> "none"
    end
  end

  defp json(status, data), do: response(status, "application/json", JSON.encode!(data))
  defp xml(status, body), do: response(status, "application/xml; charset=utf-8", body)
  defp text(status, body), do: text(status, body, [])
  defp text(status, body, headers), do: response(status, "text/plain", body, headers)
  defp no_content, do: response(204, "text/plain", "")
  defp redirect(location), do: response(302, "text/plain", "", [{"location", location}])
  defp response(status, content_type, body), do: response(status, content_type, body, [])

  defp response(status, content_type, body, headers) do
    %{status: status, content_type: content_type, body: body, headers: headers}
  end

  defp send_response(socket, response) do
    body = response.body || ""
    reason = reason_phrase(response.status)

    headers =
      [
        "HTTP/1.1 #{response.status} #{reason}\r\n",
        "content-type: #{response.content_type}\r\n",
        "content-length: #{byte_size(body)}\r\n",
        "connection: close\r\n"
      ] ++
        Enum.map(response.headers, fn {name, value} ->
          "#{name}: #{value}\r\n"
        end) ++
        ["\r\n", body]

    :gen_tcp.send(socket, headers)
  end

  defp reason_phrase(200), do: "OK"
  defp reason_phrase(201), do: "Created"
  defp reason_phrase(204), do: "No Content"
  defp reason_phrase(207), do: "Multi-Status"
  defp reason_phrase(302), do: "Found"
  defp reason_phrase(400), do: "Bad Request"
  defp reason_phrase(401), do: "Unauthorized"
  defp reason_phrase(404), do: "Not Found"
  defp reason_phrase(405), do: "Method Not Allowed"
  defp reason_phrase(_), do: "Error"

  defp read_request(socket) do
    with {:ok, headers_raw, rest} <- read_headers(socket, ""),
         {:ok, method, target, headers} <- parse_headers(headers_raw),
         {:ok, body} <- read_body(socket, rest, headers) do
      uri = URI.parse(target)

      {:ok,
       %{
         method: method,
         target: target,
         path: uri.path || "/",
         query: uri.query,
         headers: headers,
         body: body
       }}
    end
  end

  defp read_headers(socket, acc) do
    case :binary.match(acc, "\r\n\r\n") do
      {index, 4} ->
        headers = binary_part(acc, 0, index)
        rest = binary_part(acc, index + 4, byte_size(acc) - index - 4)
        {:ok, headers, rest}

      :nomatch ->
        case :gen_tcp.recv(socket, 0, 5_000) do
          {:ok, data} -> read_headers(socket, acc <> data)
          {:error, reason} -> {:error, reason}
        end
    end
  end

  defp parse_headers(headers_raw) do
    case String.split(headers_raw, "\r\n") do
      [request_line | header_lines] ->
        with [method, target, _version] <- String.split(request_line, " ", parts: 3),
             {:ok, headers} <- parse_header_lines(header_lines) do
          {:ok, method, target, headers}
        else
          _ -> {:error, :bad_request_line}
        end

      _ ->
        {:error, :empty_request}
    end
  end

  defp parse_header_lines(lines) do
    headers =
      Enum.reduce_while(lines, %{}, fn line, acc ->
        case String.split(line, ":", parts: 2) do
          [name, value] -> {:cont, Map.put(acc, String.downcase(name), String.trim(value))}
          _ -> {:halt, :error}
        end
      end)

    case headers do
      :error -> {:error, :bad_header}
      headers -> {:ok, headers}
    end
  end

  defp read_body(socket, rest, headers) do
    transfer_encoding = headers |> Map.get("transfer-encoding", "") |> String.downcase()

    if String.contains?(transfer_encoding, "chunked") do
      read_chunked_body(socket, rest, "")
    else
      read_fixed_body(socket, rest, content_length(headers))
    end
  end

  defp content_length(headers) do
    case Integer.parse(Map.get(headers, "content-length", "0")) do
      {length, ""} when length >= 0 -> length
      _ -> 0
    end
  end

  defp read_fixed_body(_socket, rest, length) when byte_size(rest) >= length do
    {:ok, binary_part(rest, 0, length)}
  end

  defp read_fixed_body(socket, rest, length) do
    missing = length - byte_size(rest)

    case :gen_tcp.recv(socket, missing, 5_000) do
      {:ok, data} -> {:ok, rest <> data}
      {:error, reason} -> {:error, reason}
    end
  end

  defp read_chunked_body(socket, buffer, acc) do
    with {:ok, line, buffer} <- take_crlf_line(socket, buffer),
         [size_text | _extensions] <- String.split(String.trim(line), ";", parts: 2),
         {size, ""} <- Integer.parse(size_text, 16),
         {:ok, buffer} <- ensure_buffer(socket, buffer, size + 2) do
      if size == 0 do
        {:ok, acc}
      else
        chunk = binary_part(buffer, 0, size)
        rest = binary_part(buffer, size + 2, byte_size(buffer) - size - 2)
        read_chunked_body(socket, rest, acc <> chunk)
      end
    else
      _ -> {:error, :bad_chunked_body}
    end
  end

  defp take_crlf_line(socket, buffer) do
    case :binary.match(buffer, "\r\n") do
      {index, 2} ->
        line = binary_part(buffer, 0, index)
        rest = binary_part(buffer, index + 2, byte_size(buffer) - index - 2)
        {:ok, line, rest}

      :nomatch ->
        case :gen_tcp.recv(socket, 0, 5_000) do
          {:ok, data} -> take_crlf_line(socket, buffer <> data)
          {:error, reason} -> {:error, reason}
        end
    end
  end

  defp ensure_buffer(_socket, buffer, size) when byte_size(buffer) >= size, do: {:ok, buffer}

  defp ensure_buffer(socket, buffer, size) do
    case :gen_tcp.recv(socket, size - byte_size(buffer), 5_000) do
      {:ok, data} -> ensure_buffer(socket, buffer <> data, size)
      {:error, reason} -> {:error, reason}
    end
  end

  defp pad2(n) when n < 10, do: "0#{n}"
  defp pad2(n), do: Integer.to_string(n)
end
