#!/usr/bin/env bash

register_documented_integration_cases() {
    local heading number title section group mode func id slug

    while IFS= read -r heading; do
        number="${heading%% *}"
        title="${heading#* }"
        section="${number%%.*}"
        mode="agent"

        case "$section" in
            1)
                group="account"
                func="scenario_account_agent"
                ;;
            2)
                group="mailbox"
                func="scenario_mailbox_agent"
                ;;
            3)
                group="identity"
                func="scenario_identity_agent"
                ;;
            4 | 5 | 6 | 25)
                group="email"
                func="scenario_email_read_agent"
                ;;
            7 | 8 | 9 | 10 | 11 | 12 | 13 | 14 | 15 | 16 | 17 | 18 | 19)
                group="email"
                func="scenario_email_mutation_agent"
                ;;
            20 | 21 | 22 | 23 | 24)
                group="utility"
                func="scenario_utility_agent"
                ;;
            26)
                group="calendar"
                func="scenario_calendar_agent"
                ;;
            27 | 28 | 29 | 30 | 31 | 32 | 33 | 34 | 35)
                group="event"
                func="scenario_event_agent"
                ;;
            36)
                group="todo"
                func="scenario_todo_agent"
                ;;
            37)
                group="contacts"
                func="scenario_contacts_agent"
                ;;
            38)
                group="address-book"
                func="scenario_address_book_agent"
                ;;
            *)
                group="misc"
                func="scenario_utility_agent"
                ;;
        esac

        case "$number" in
            1.1 | 1.13 | 1.14 | 2.11 | 9.4 | 17.6 | 26.12 | 31.3 | 36.13 | 37.13 | 38.12)
                mode="human"
                group="tty"
                func="scenario_tty_human"
                ;;
        esac

        slug=$(integration_slug "$title")
        id="$group.$slug"
        register_case "$mode" "$group" "$id" "$func" "$heading" "$title"
    done < <(awk '/^### /{sub(/^### /,""); print}' "$ROOT/tests/integration.md")
}

integration_slug() {
    local value="$1"
    value=$(printf "%s" "$value" | tr '[:upper:]' '[:lower:]')
    value=$(printf "%s" "$value" | sed -E 's/[^a-z0-9]+/./g; s/^\.//; s/\.$//')
    printf "%s" "$value"
}
