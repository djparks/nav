# nav widget for zsh. Add this to ~/.zshrc:
#
#     eval "$({{nav}} --widget zsh)"
#
# Then press Ctrl-G to pick a cheat. The command is inserted at the cursor,
# so you can edit it before pressing Enter yourself.

_nav_widget() {
    local selected
    # nav draws its list on /dev/tty and writes only the chosen command to
    # stdout, which is what the command substitution captures.
    selected="$({{nav}} --print "$@" </dev/tty)"
    local ret=$?

    # nav has been drawing over the screen, so zsh has to put its prompt back.
    zle reset-prompt

    if [[ $ret -eq 0 && -n $selected ]]; then
        # LBUFFER is the part of the line before the cursor, so appending to
        # it inserts the command where the cursor is.
        LBUFFER="${LBUFFER}${selected}"
    fi
    return 0
}

zle -N _nav_widget
bindkey '^g' _nav_widget
