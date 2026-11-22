# Gravando as mídias do README

O README já tem o GIF do `shanks health` (com dados de exemplo), o banner da CLI e prints reais do Grafana e do HDFS tirados do relatório de benchmarks. Falta só uma gravação real do `shanks start`, que precisa do cluster rodando. O print do Grafana abaixo é opcional, caso você queira um mais novo.

## 1. GIF do `shanks start` com VHS

[VHS](https://github.com/charmbracelet/vhs) grava um terminal a partir de um roteiro (`.tape`).

```bash
# no master
go install github.com/charmbracelet/vhs@latest
sudo apt-get install -y ffmpeg ttyd   # dependências do VHS

cd ~/S.H.A.N.K.S
# opcional: rode um `stop` antes para o start mostrar tudo subindo
sudo ./shanks stop --config ./config.local.yml

sudo -v                               # deixa o sudo em cache para não pedir senha na gravação
vhs docs/demo/start.tape              # gera docs/assets/demo-start.gif
```

Ajuste o tempo do `Sleep` em [`demo/start.tape`](demo/start.tape) para o tempo real do seu `start`. O tape usa reprodução acelerada; mantenha o resultado abaixo de 20 segundos e 5 MB. Se ficar grande, diminua `Set Width`/`Set Height`, `Framerate` ou o `Sleep`.

Antes de gravar, confira se nada sensível aparece na tela: IPs públicos, usuários, tokens do Jupyter.

## 2. Regravar a TUI sem cluster

O tape da TUI usa o mesmo pacote `tui` da aplicação com dados determinísticos de exemplo:

```bash
vhs docs/demo/health.tape
```

Ele gera `docs/assets/health-tui.gif` e usa o prompt genérico `shanks@master`.

## 3. Print ou GIF do Grafana

1. Abra `http://IP_DO_MASTER:3000` e entre no dashboard **Overview Cluster** (ou HDFS/YARN).
2. Rode um job para os gráficos se mexerem, por exemplo:
   ```bash
   docker exec hadoop-master hadoop jar \
     /home/hadoop/hadoop/share/hadoop/mapreduce/hadoop-mapreduce-examples-3.4.0.jar \
     teragen 10000000 /shanks/teragen-demo
   ```
3. Tire um print (`docs/assets/grafana.png`) ou grave a tela com o [Peek](https://github.com/phw/peek) / ScreenToGif e salve como `docs/assets/grafana.gif`.

## 4. Ativar no README

Em `README.md` e `README.pt-BR.md`, remova o comentário `<!-- TODO ... -->` em volta do bloco com `demo-start.gif`.

## Dica para posts

Para LinkedIn/Twitter, um vídeo curto (MP4) engaja mais que GIF:

```bash
ffmpeg -i docs/assets/demo-start.gif -movflags faststart -pix_fmt yuv420p \
  -vf "scale=trunc(iw/2)*2:trunc(ih/2)*2" demo-start.mp4
```
