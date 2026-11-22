# Grava o `shanks start` de um cluster real.
# Uso (na raiz do repo, no master): vhs docs/demo/start.tape
Output docs/assets/demo-start.gif

Set Shell "bash"
Set FontSize 16
Set Width 1400
Set Height 800
Set Theme "Catppuccin Mocha"
Set TypingSpeed 50ms
Set Framerate 10
Set PlaybackSpeed 4.0
Set Padding 24

Hide
Type "export PS1='shanks@master:~/S.H.A.N.K.S$ ' TERM=xterm-256color COLORTERM=truecolor"
Enter
Type "clear"
Enter
Show
Sleep 500ms

Type "sudo ./shanks start --config ./config.local.yml"
Sleep 500ms
Enter

# Ajuste para o tempo que o start leva no seu cluster (com imagens já construídas).
Sleep 60s

Type "sudo ./shanks health --config ./config.local.yml"
Sleep 500ms
Enter
Sleep 3s
Down
Sleep 1s
Down
Sleep 2s
Type "q"
Sleep 1s
