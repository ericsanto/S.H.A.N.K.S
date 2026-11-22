# S.H.A.N.K.S

> Orquestrador de clusters Hadoop distribuídos sobre Docker, com configuração remota por SSH e observabilidade via Prometheus e Grafana.

O **S.H.A.N.K.S** automatiza a preparação e a operação de um cluster Apache Hadoop formado por uma máquina coordenadora (**NameNode/master**) e uma ou mais máquinas de processamento (**DataNodes/workers**). A ferramenta roda no master, lê a topologia de um YAML, configura a resolução de nomes, calcula limites de memória do YARN, cria as imagens Docker e inicia os serviços local e remotamente.

Este guia é voltado a quem deseja instalar, configurar e usar a ferramenta. O projeto está em desenvolvimento; consulte [Limitações conhecidas](#limitações-conhecidas) e [Segurança](#segurança) antes de usá-lo fora de um laboratório.

## Sumário

- [Recursos](#recursos)
- [Arquitetura](#arquitetura)
- [Como funciona](#como-funciona)
- [Tecnologias](#tecnologias)
- [Pré-requisitos](#pré-requisitos)
- [Instalação](#instalação)
- [Configuração](#configuração)
- [Uso da CLI](#uso-da-cli)
- [Portas e interfaces](#portas-e-interfaces)
- [Validação](#validação)
- [Persistência](#persistência)
- [Benchmarks](BENCHMARKS.pt-BR.md)
- [Solução de problemas](#solução-de-problemas)
- [Segurança](#segurança)
- [Limitações conhecidas](#limitações-conhecidas)

## Recursos

- CLI em Go para iniciar, parar, inspecionar e remover o cluster.
- Execução distribuída com Docker Compose em cada máquina.
- HDFS com NameNode e DataNodes.
- YARN com ResourceManager e NodeManagers.
- Limite de memória do YARN configurável por nó.
- Atualização automática de um bloco gerenciado em `/etc/hosts`.
- Comunicação do master com workers por SSH.
- Persistência do HDFS em volumes Docker.
- JMX Exporter, Node Exporter, Prometheus e dashboards Grafana.
- Painel de saúde no terminal.

## Arquitetura

![Arquitetura do S.H.A.N.K.S](images/arquitetura.svg)

O master hospeda a CLI, os serviços centrais e a observabilidade. Cada worker hospeda um DataNode e um NodeManager. Os containers usam `network_mode: host`: as portas são publicadas diretamente na rede de cada máquina, sem uma rede Docker isolada entre os nós.

| Local | Componentes |
| --- | --- |
| Master | CLI, NameNode, DataNode local, ResourceManager, NodeManager, Prometheus, Grafana e Node Exporter |
| Worker | DataNode, NodeManager e Node Exporter |
| Todos | Docker Engine, Compose, repositório em `~/S.H.A.N.K.S`, SSH e entradas no `/etc/hosts` |

## Como funciona

![Fluxo do comando start](images/fluxo-start.svg)

Ao executar `sudo ./shanks start --config ./config.local.yml`:

1. A CLI lê o master e os workers do YAML.
2. Cria um bloco com IP e nome de todos os nós.
3. Envia o bloco por SSH e executa `config-hosts-shanks.sh` em cada worker.
4. Atualiza o `/etc/hosts` do master. O conteúdo fica entre `# START S.H.A.N.K.S #` e `# END S.H.A.N.K.S #`.
5. Converte cada `yarn_limit` de GB para MB. Se o pedido exceder a RAM do host, usa 70% da memória detectada.
6. Gera `.env` no master e o distribui aos workers por SCP.
7. Verifica e, quando necessário, constrói `hadoop-base` em cada máquina.
8. Executa o Compose do master e, paralelamente, o Compose dos workers.
9. Os entrypoints geram `core-site.xml`, `hdfs-site.xml`, `yarn-site.xml` e `mapred-site.xml`.
10. Na primeira execução o NameNode é formatado; depois HDFS e YARN são iniciados.

Os dados do HDFS permanecem nos volumes Docker entre um `stop` e outro `start`.

## Tecnologias

| Tecnologia | Uso |
| --- | --- |
| Go 1.25 | CLI e coleta de saúde |
| Cobra | Comandos `start`, `stop`, `health` e `prune` |
| Bubble Tea + Lip Gloss | Interface no terminal |
| `x/crypto/ssh` | Execução remota |
| YAML v3 | Leitura do inventário |
| Docker + Compose | Build e ciclo de vida dos containers |
| Ubuntu 22.04 + OpenJDK 8 | Base de execução |
| Apache Hadoop 3.4.0 | HDFS, YARN e MapReduce |
| Prometheus + Grafana | Métricas e dashboards |
| JMX Exporter 1.6.0 + Node Exporter | Exportação de métricas |
| ZeroTier | Rede virtual opcional |

## Pré-requisitos

O instalador atual é específico para **Ubuntu com APT e systemd**. Execute a preparação em todas as máquinas.

- usuário comum com `sudo` em cada host;
- conectividade IP entre todos os nós e TCP 22 nos workers;
- acesso à internet durante instalação e primeiro build;
- arquitetura suportada pelas imagens usadas;
- pelo menos 1,024 GB em cada `yarn_limit`;
- espaço para imagens Docker e dados HDFS;
- Go compatível com o `go.mod` no master para compilar a CLI.

> A CLI procura a chave privada em `~/.ssh/id_rsa` do usuário que chamou `sudo`. Outro caminho ainda não é configurável.

## Instalação

### 1. Rede

Os IPs do YAML devem ser alcançáveis entre os nós. Se estiverem em redes diferentes, use uma VPN ou ZeroTier:

```bash
sudo zerotier-cli join SEU_NETWORK_ID
sudo zerotier-cli listnetworks
ping -c 3 IP_DO_OUTRO_NO
```

Autorize os membros no painel ZeroTier. O ZeroTier é opcional quando já existe uma rede roteável.

### 2. Instalador em todos os nós

O `install.sh` carrega `docker-configure.sh` e `zerotier-configure.sh` do
repositório. Portanto, clone o projeto antes de executar o instalador. Em cada
máquina, use:

```bash
sudo apt-get update
sudo apt-get install -y git

cd "$HOME"
git clone --branch staging --single-branch https://github.com/ericsanto/S.H.A.N.K.S.git
cd S.H.A.N.K.S
sudo chmod +x install.sh
sudo ./install.sh
```

Execute `install.sh` a partir da raiz do repositório, como no comando acima,
para que os arquivos carregados por `source` sejam encontrados.

O script oferece suporte a Ubuntu, Debian, Raspbian e Arch Linux. No Arch,
instala Docker, Docker Compose e, quando uma GPU NVIDIA é detectada, o pacote
`nvidia-container-toolkit` do repositório oficial.

O script:

- atualiza os pacotes do sistema;
- cria o grupo `shanks`;
- instala `/usr/local/bin/config-hosts-shanks.sh`;
- cria a regra limitada em `/etc/sudoers.d/shanks`;
- instala/inicia ZeroTier;
- instala Docker Engine, Buildx e Compose;
- registra o runtime NVIDIA no Docker quando `nvidia-smi` está disponível;
- inclui o usuário no grupo `docker`;
- utiliza o projeto previamente clonado em `~/S.H.A.N.K.S`.

> O script altera pacotes, grupos, sudoers e serviços. Revise [install.sh](../install.sh) antes de executá-lo.

Saia e entre novamente na sessão para aplicar os grupos, então valide:

```bash
docker --version
docker compose version
zerotier-cli status
groups
```

### 3. SSH do master para os workers

No master:

```bash
ssh-keygen -t rsa -b 4096 -f "$HOME/.ssh/id_rsa"
ssh-copy-id -i "$HOME/.ssh/id_rsa.pub" usuario@IP_DO_WORKER
ssh -i "$HOME/.ssh/id_rsa" usuario@IP_DO_WORKER 'hostname && docker --version'
```

O usuário remoto precisa usar Docker sem `sudo` e executar o helper permitido pelo sudoers:

```bash
ssh usuario@IP_DO_WORKER 'sudo -n /usr/local/bin/config-hosts-shanks.sh </dev/null'
```

Esse último teste pode criar um bloco vazio; o `start` o substitui.

### 4. Compilar a CLI no master

O instalador não compila o binário:

```bash
cd "$HOME/S.H.A.N.K.S"
go mod download
go build -o shanks .
./shanks --help
```

### Ambiente de machine learning

O `start` constrói variantes do `hadoop-base` com Python 3.11.14, PySpark
3.5.3, NumPy 2.2.6 e PyTorch 2.9.1. Nós com `gpu: true` recebem a variante
CUDA 12.6 com NCCL; os demais recebem PyTorch CPU. As imagens usam as tags:

- `hadoop-base:ml311-cu126` para nós com GPU;
- `hadoop-base:ml311-cpu` para nós sem GPU;
- `shanks-jupyter:ml311` para o Jupyter e seu kernel Python 3.11.

O notebook `SHANKS_duas_GPUs_Jupyter.ipynb` é disponibilizado automaticamente
em `/home/jovyan/work` e valida dois executores YARN antes de iniciar um treino
distribuído com `TorchDistributor` e NCCL.

Para validar uma imagem CUDA diretamente em um nó GPU:

```bash
docker run --rm --gpus all \
  --entrypoint /opt/shanks-venv/bin/python \
  hadoop-base:ml311-cu126 \
  /opt/shanks-venv/verify_environment.py --flavor=cu126 --gpu
```

O driver NVIDIA e o NVIDIA Container Toolkit continuam sendo requisitos do
host. O build valida versões e suporte NCCL; o comando acima valida acesso real
à GPU em runtime.

Use uma versão de Go compatível com [go.mod](../go.mod), atualmente Go 1.25. Prefira recompilar o binário presente no repositório para a arquitetura do master.

## Configuração

```bash
cd "$HOME/S.H.A.N.K.S"
cp config.yml config.local.yml
```

Exemplo mínimo:

```yaml
cluster:
  replication_factor: 1

  namenode:
    user: "usuario-master"
    name: "master"
    ip: "10.10.0.10"
    yarn_limit: "2.0"
    cpu: "2"

  datanodes:
    - user: "usuario-worker-1"
      name: "datanode1"
      ip: "10.10.0.11"
      yarn_limit: "2.0"
      cpu: "2"
    - user: "usuario-worker-2"
      name: "datanode2"
      ip: "10.10.0.12"
      yarn_limit: "4.0"
      cpu: "4"

  storage:
    type: "hdfs"
```

| Campo | Descrição |
| --- | --- |
| `namenode.user` | Usuário local do master |
| `namenode.name` | Nome do master; a configuração atual espera `master` |
| `namenode.ip` | IP alcançável do master |
| `namenode.yarn_limit` | Memória do YARN em GB, como string |
| `namenode.cpu` | Quantidade de vcores anunciados ao YARN, como string |
| `namenode.gpu` | Opcional; use `true` para disponibilizar uma GPU NVIDIA ao NodeManager da master. Omitido equivale a `false` |
| `datanodes[].user` | Usuário da conexão SSH |
| `datanodes[].name` | Nome lógico do worker |
| `datanodes[].ip` | IP alcançável do worker |
| `datanodes[].yarn_limit` | Memória do YARN em GB |
| `datanodes[].cpu` | Quantidade de vcores anunciados ao YARN, como string |
| `datanodes[].gpu` | Opcional; use `true` para disponibilizar uma GPU NVIDIA ao NodeManager do worker. Omitido equivale a `false` |
| `replication_factor` | Fator de replicação do HDFS; não pode exceder o total de nós |
| `storage.type` | `hdfs` ou `s3` para o backend RustFS |

### Alvos do Prometheus

O comando `start` gera [new_cluster/master/prometheus.yml](../new_cluster/master/prometheus.yml) a partir dos nomes no inventário:

- master: portas `9404`, `9405` e `9100`;
- workers: portas `9406`, `9407` e `9100`.

Os nomes precisam resolver em todas as máquinas. Se os targets não ficarem ativos, confira o bloco gerenciado no `/etc/hosts` e `http://IP_DO_MASTER:9090/targets`.

## Uso da CLI

Execute na raiz `~/S.H.A.N.K.S`. Hoje o `sudo` é necessário para alterar o `/etc/hosts` local; a CLI recupera o home original por `SUDO_USER`.

### Iniciar

```bash
cd "$HOME/S.H.A.N.K.S"
sudo ./shanks start --config ./config.local.yml
```

O primeiro build baixa e compila a base Hadoop em **cada nó** e pode demorar. O NameNode só é formatado quando o volume não contém `current`.

### Saúde

```bash
sudo ./shanks health --config ./config.local.yml
```

Use `↑`/`↓` para navegar e `q` para sair. O painel lê status, CPU e RAM via Docker e HDFS via `dfsadmin -report`. A coleta YARN ainda está desabilitada.

### Parar e preservar dados

```bash
sudo ./shanks stop --config ./config.local.yml
```

Executa `docker compose down` no master e workers, preservando volumes, imagens, `/etc/hosts` e `.env`.

### Remover cluster e dados

```bash
sudo ./shanks prune --config ./config.local.yml
```

> **Perigo:** `prune` usa `docker compose down -v`, remove imagens Hadoop/monitoramento e apaga volumes HDFS/Grafana. Atualmente não pede confirmação. Faça backup.

Nos workers ele também solicita a senha de `sudo` para remover o bloco do `/etc/hosts`.

### Ajuda

```bash
./shanks --help
./shanks start --help
./shanks stop --help
./shanks health --help
./shanks prune --help
```

## Portas e interfaces

| Serviço | Host | Porta | Acesso |
| --- | --- | :---: | --- |
| HDFS NameNode | Master | `9870` | `http://IP_DO_MASTER:9870` |
| HDFS RPC | Master | `9000` | Comunicação interna |
| YARN ResourceManager | Master | `8088` | `http://IP_DO_MASTER:8088` |
| Grafana | Master | `3000` | `http://IP_DO_MASTER:3000` |
| Prometheus | Master | `9090` | `http://IP_DO_MASTER:9090` |
| Jupyter (PySpark) | Master | `8888` | `http://IP_DO_MASTER:8888` |
| Spark Application UI | Host do driver | `4040` | Enquanto a aplicação roda; sessões extras usam `4041`+ |
| Spark driver / block manager | Master | `37001` / `37002` | Fixadas em `start-jupyter.sh` |
| YARN NodeManager UI | Todos | `8042` | `http://IP_DO_NO:8042` |
| HDFS DataNode | Todos com DataNode | `9866` / `9864` | Transferência de blocos / painel web |
| Node Exporter | Todos | `9100` | Métricas do host |
| JMX NameNode | Master | `9404` | Prometheus |
| JMX ResourceManager | Master | `9405` | Prometheus |
| JMX DataNode | Workers | `9406` | Prometheus |
| JMX NodeManager | Todos | `9407` | Prometheus |
| SSH | Workers | `22` | Administração pela CLI |

Restrinja essas portas por firewall/VPN conforme necessário.

## Validação

```bash
docker ps
ssh usuario@IP_DO_WORKER 'docker ps'
docker exec master hdfs dfsadmin -report
docker exec master yarn node -list
```

Teste de leitura e escrita:

```bash
docker exec master hdfs dfs -mkdir -p /shanks/teste
docker exec master sh -c 'printf "cluster operacional\n" >/tmp/shanks.txt'
docker exec master hdfs dfs -put -f /tmp/shanks.txt /shanks/teste/
docker exec master hdfs dfs -cat /shanks/teste/shanks.txt
```

Teste MapReduce:

```bash
docker exec master hadoop jar \
  /home/hadoop/hadoop/share/hadoop/mapreduce/hadoop-mapreduce-examples-3.4.0.jar \
  teragen 100000 /shanks/teragen
```

Acompanhe em `http://IP_DO_MASTER:8088`.

## Persistência

| Comando | Containers | Volumes | Imagens | `/etc/hosts` | `.env` |
| --- | --- | --- | --- | --- | --- |
| `start` | Cria/inicia | Cria/reutiliza | Constrói | Cria/substitui bloco | Cria/distribui |
| `stop` | Para/remove | Preserva | Preserva | Preserva | Preserva |
| `prune` | Para/remove | **Remove** | **Remove** | Remove bloco | Não remove |

Volumes principais: `master_namenode_data`, `master_namenode_data_datanode`, `master_grafana` e `worker_datanode_data` em cada worker. O Compose pode prefixar seus nomes. Faça backup lógico com `hdfs dfs -get` antes do `prune`.

## Solução de problemas

### Chave privada não encontrada

```bash
ls -l "$HOME/.ssh/id_rsa"
chmod 700 "$HOME/.ssh"
chmod 600 "$HOME/.ssh/id_rsa"
```

### Falha de SSH

```bash
ssh -i "$HOME/.ssh/id_rsa" usuario@IP_DO_WORKER
```

Verifique IP, usuário, porta 22, firewall e `authorized_keys`.

### Docker: `permission denied`

Entre novamente na sessão após o instalador e valide `groups` e `docker ps`.

### Falha no `/etc/hosts`

```bash
sudo visudo -cf /etc/sudoers.d/shanks
sudo -n /usr/local/bin/config-hosts-shanks.sh </dev/null
```

### Grafana sem métricas

Corrija os IPs do `prometheus.yml` e consulte `http://IP_DO_MASTER:9090/targets`.

### `health` não encontra worker

O Compose fixa o container como `worker`, mas o coletor consulta `datanodes[].name`. Se forem diferentes, a coleta falha; veja as limitações.

### Logs

```bash
cd "$HOME/S.H.A.N.K.S/new_cluster/master"
docker compose -f docker-compose.master.yml logs --tail=200

ssh usuario@IP_DO_WORKER \
  'cd "$HOME/S.H.A.N.K.S/new_cluster/worker" && docker compose -f docker-compose.worker.yml logs --tail=200'
```

## Segurança

- O SSH usa `ssh.InsecureIgnoreHostKey()` e não autentica a identidade do host. Use uma rede confiável.
- Não versione `.env`, senhas, inventários reais ou chaves. `new_cluster/ssh` contém material de chave no estado atual: **não o reutilize** e rotacione qualquer chave exposta.
- Restrinja Hadoop, Prometheus, Grafana e exporters por firewall/VPN; `network_mode: host` os expõe conforme as interfaces do host.
- Troque credenciais padrão do Grafana antes de exposição externa.
- Revise o script remoto do instalador e prefira fixar uma tag/commit em vez do branch `staging`.
- `prune` é destrutivo e não possui manifesto para restaurar o estado anterior.

## Limitações conhecidas

- Caminho `~/S.H.A.N.K.S` fixo em todos os nós.
- O instalador suporta Ubuntu, Debian, Raspbian, Arch, Manjaro e Garuda com `systemd`; não instala Go nem compila a CLI.
- Chave SSH fixa em `~/.ssh/id_rsa` e porta fixa em 22.
- Validação da chave do host SSH desabilitada.
- Os targets do Prometheus são gerados pelo `start`, mas continuam usando descoberta estática por nome.
- O Compose deriva o nome e o hostname dos workers do inventário; um compose antigo no host remoto ainda pode divergir do `health`.
- Memória e vcores do YARN são configuráveis; `spark_limit` é escrito como `SPARK_WORKER_MEMORY`, mas o fluxo atual usa Spark sobre YARN.
- A TUI anuncia `enter` e `r`, mas esses atalhos não estão implementados.
- Coleta YARN do `health` desabilitada.
- `prune` não confirma, não remove `.env` e pode remover imagens compartilhadas.
- Não há rollback se `start` falhar parcialmente.
- O `config.yml` contém uma topologia de desenvolvimento; crie seu arquivo local.

## Estrutura

```text
.
├── main.go                         # entrada da CLI
├── cli/backend/{cmd,models,usecase}
├── tui/                            # painel de saúde
├── new_cluster/
│   ├── Dockerfile.base
│   ├── master/ e worker/
│   ├── scripts/                    # configuração e entrypoints
│   ├── jmx/ e grafana/
├── config.yml                      # inventário de exemplo
├── config-shanks-hosts.sh
├── install.sh
└── docs/images/                    # diagramas
```

## Desenvolvimento e contribuição

```bash
go mod download
gofmt -w main.go cli tui
go test ./...
go vet ./...
go build -o shanks .
```

Não inclua IPs reais, `.env`, binários ou chaves. Em issues, informe SO/arquitetura, versões de Go/Docker/Compose, comando, logs sem segredos e topologia.

## Licença

O projeto ainda não declara uma licença: [cli/backend/LICENSE](../cli/backend/LICENSE) está vazio. Até que uma licença válida seja adicionada, não apresente o repositório como MIT. As dependências mantêm suas respectivas licenças.
