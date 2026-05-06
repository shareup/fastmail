defmodule Fakemail.Application do
  @moduledoc false

  use Application

  @impl true
  def start(_type, _args) do
    port =
      System.get_env("FAKEMAIL_PORT", "0")
      |> String.to_integer()

    children = [
      {Task.Supervisor, name: Fakemail.TaskSupervisor},
      {Fakemail.Server, port: port}
    ]

    Supervisor.start_link(children, strategy: :one_for_one, name: Fakemail.Supervisor)
  end
end
