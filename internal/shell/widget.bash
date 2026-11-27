# nav widget for bash. Add this to ~/.bashrc:
#
#     eval "$({{nav}} --widget bash)"
#
# Then press Ctrl-G to pick a cheat. The command is inserted at the cursor,
# so you can edit it before pressing Enter yourself.

_nav_widget() {
    local selected
    # nav draws its list on /dev/tty and writes only the chosen command to
    # stdout, which is what the command substitution captures. Redirecting
    # stdin keeps the widget working when readline has stdin busy.
    selected="$({{nav}} --print "$@" </dev/tty)" || return

    # Nothing was chosen: leave the line exactly as it was.
    [[ -n $selected ]] || return

    # READLINE_LINE and READLINE_POINT are readline's line and cursor, which
    # `bind -x` lets a function change.
    READLINE_LINE="${READLINE_LINE:0:READLINE_POINT}${selected}${READLINE_LINE:READLINE_POINT}"
    READLINE_POINT=$((READLINE_POINT + ${#selected}))
}

bind -x '"\C-g": _nav_widget'
