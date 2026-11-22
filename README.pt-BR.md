<div align="center">

<img src="docs/assets/banner.png" alt="Banner do S.H.A.N.K.S" width="640">

### Transforme os PCs velhos do armário num cluster Hadoop + Spark com um comando.

[![Site](https://img.shields.io/badge/site-shanks--distributed--lab-7D56F4?logo=googlechrome&logoColor=white)](https://shanks-distributed-lab.ericjesus403.chatgpt.site/)
[![Benchmarks](https://img.shields.io/badge/benchmarks-18%20n%C3%B3s%20%C2%B7%206%20pa%C3%ADses-02BF87)](docs/BENCHMARKS.pt-BR.md)
[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)](go.mod)
[![Hadoop](https://img.shields.io/badge/Hadoop-3.4-66CCFF?logo=apachehadoop&logoColor=black)](https://hadoop.apache.org/)
[![PySpark](https://img.shields.io/badge/PySpark-3.5-E25A1C?logo=apachespark&logoColor=white)](https://spark.apache.org/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)](https://docs.docker.com/compose/)
[![Grafana](https://img.shields.io/badge/Grafana-dashboards-F46800?logo=grafana&logoColor=white)](https://grafana.com/)
[![Licença não especificada](https://img.shields.io/badge/licen%C3%A7a-n%C3%A3o%20especificada-lightgrey)](cli/backend/LICENSE)
[![PRs bem-vindos](https://img.shields.io/badge/PRs-bem--vindos-brightgreen)](#-como-contribuir)

🌐 **[Site do projeto](https://shanks-distributed-lab.ericjesus403.chatgpt.site/)** · 📈 **[Benchmarks](docs/BENCHMARKS.pt-BR.md)** · [English](README.md) · **Português**

</div>

---

Montar um cluster Hadoop de verdade costuma custar um fim de semana de SSH, arquivos XML e `/etc/hosts` editado à mão em cada máquina. O **S.H.A.N.K.S** faz isso por você: descreva suas máquinas num YAML pequeno, rode `shanks start` e pronto, você tem **HDFS, YARN, PySpark, Jupyter, Prometheus e Grafana** rodando em todas elas com Docker.

Foi feito para home labs, laboratórios de faculdade e para quem quer aprender engenharia de dados distribuída em hardware real, e não num sandbox de um nó só.

> 🌍 **Testado de verdade:** um cluster de 18 máquinas em **6 países**: 9 Raspberry Pi, 2 notebooks (um com RTX 3050) e VMs da AWS na Índia, Austrália, Japão, Reino Unido, Canadá e EUA, todas conectadas pelo ZeroTier. [Veja os resultados ↓](#-testado-em-18-máquinas-em-6-países)

<div align="center">
  <img src="docs/assets/health-tui.gif" alt="shanks health: painel no terminal com todos os nós do cluster" width="900">
  <br>
  <sub><code>shanks health</code>: cada nó, seus containers, CPU, RAM e uso do HDFS, ao vivo no terminal (dados de exemplo).</sub>
</div>

<!--
  TODO: adicionar uma gravação real do `shanks start` aqui. Veja docs/RECORDING.md.
<div align="center">
  <img src="docs/assets/demo-start.gif" alt="shanks start subindo um cluster" width="900">
</div>
-->

## ✨ Por que usar?

| | |
| --- | --- |
| 🚀 **Um comando** | `shanks start` configura os hosts, constrói as imagens e sobe todos os nós em paralelo via SSH. |
| 🖥️ **Qualquer máquina** | Notebooks, desktops, Raspberry Pi, VMs na nuvem. Máquinas em redes diferentes, até em outros continentes, entram pelo ZeroTier. |
| 🐘 **Hadoop de verdade** | HDFS (NameNode + DataNodes) e YARN (ResourceManager + NodeManagers) no Hadoop 3.4. |
| ⚡ **Spark + Jupyter prontos** | Um Jupyter com PySpark 3.5 já conectado ao YARN. Abra um notebook e submeta jobs. |
| 🎮 **Suporte a GPU** | Marque um nó com `gpu: true` e ele recebe uma imagem CUDA 12.6 com PyTorch e NCCL para treino distribuído. |
| 📊 **Observabilidade inclusa** | Prometheus, JMX e Node Exporter, com dashboards prontos do Grafana para HDFS, YARN e o cluster. |
| 🩺 **Painel no terminal** | `shanks health` mostra o estado de cada nó sem abrir o navegador. |
| 💾 **Seus dados ficam** | O HDFS vive em volumes Docker. Dê `stop` e `start` de novo e está tudo lá. |

## 🌍 Testado em 18 máquinas em 6 países

<div align="center">
  <img src="docs/assets/cluster-map.gif" alt="Mapa animado: 18 nós no Brasil, Índia, Austrália, Japão, Reino Unido, Canadá e EUA conectando à master pelo ZeroTier" width="900">
</div>

Em outubro de 2026 o S.H.A.N.K.S passou por uma bateria completa de benchmarks num cluster propositalmente heterogêneo: CPUs diferentes, ARM e x86, internet residencial e nuvem, duas cidades de Sergipe e outros cinco países.

| Máquinas | Onde | Papel |
| --- | --- | --- |
| 1 desktop | Lagarto–SE | Master (NameNode, ResourceManager, Jupyter, Grafana) |
| 9 Raspberry Pi (ARM64) | Aracaju–SE | DataNode + NodeManager |
| 2 notebooks, um com **RTX 3050** | Lagarto–SE | DataNode + NodeManager (nó com GPU) |
| 6 VMs AWS (2 vCPU, 4 GB) | 🇮🇳 Índia · 🇦🇺 Austrália · 🇯🇵 Japão · 🇬🇧 Reino Unido · 🇨🇦 Canadá · 🇺🇸 EUA | DataNode + NodeManager |

**18 DataNodes vivos · 2,39 TB de HDFS · 64 GiB e 44 vcores para o YARN**

<div align="center">
  <img src="docs/assets/hdfs-18-datanodes.png" alt="HDFS NameNode: 18 nós vivos, 0 mortos, 2,39 TB configurados" width="800">
  <br><sub>HDFS NameNode: 18 DataNodes vivos, nenhum morto.</sub>
</div>

### Resultados

> 📈 Tabelas completas e metodologia: **[docs/BENCHMARKS.pt-BR.md](docs/BENCHMARKS.pt-BR.md)**

| Carga | Resultado |
| --- | --- |
| **TeraSort 5 GB** | 18 min 34 s com 1 reducer → **5 min 35 s com 17 reducers (3,3× mais rápido)** |
| TeraSort 10 GB | 12 min 36 s → 8 min 49 s com 17 reducers (1,4× mais rápido) |
| TeraSort 20 GB | 36 min 31 s com 1 reducer, 37 min 58 s com 17 (sem ganho nesse volume) |
| TeraValidate 20 GB | 32 min 51 s em 1 arquivo → **4 min 25 s em 17 arquivos (7,4× mais rápido)** |
| TestDFSIO escrita 10 GB | 69,5 s de relógio (~144 MB/s no cluster) |
| **GPU pelo Jupyter** | Notebook → Spark no YARN → PyTorch/CUDA na RTX 3050: **~3,76 TFLOP/s FP32** sustentados por 4 minutos, resultado salvo no HDFS |

<div align="center">
  <img src="docs/assets/grafana-terasort-network.gif" alt="Grafana: tráfego de rede de cada nó pelo ZeroTier durante o TeraSort de 5 GB" width="900">
  <br><sub>Grafana durante o TeraSort de 5 GB: cada faixa é uma máquina recebendo dados pelo ZeroTier.</sub>
  <br><br>
  <img src="docs/assets/grafana-yarn-containers.gif" alt="Grafana: containers YARN alocados em cada nó" width="900">
  <br><sub>Containers YARN alocados em cada NodeManager no mesmo job.</sub>
</div>

São execuções únicas com replicação 1 no HDFS, não um benchmark controlado. **O rack awareness não foi usado:** o Hadoop enxergou as 18 máquinas como um único `/default-rack`, mesmo estando em continentes diferentes, então não sabia quais nós estavam perto uns dos outros. A próxima rodada vai repetir esses testes com o rack awareness ativado, para medir se a topologia faz diferença. Elas mostram o que a ferramenta faz com o hardware que você já tem, inclusive onde um cluster espalhado por continentes chega no limite. Números completos e metodologia em [docs/BENCHMARKS.pt-BR.md](docs/BENCHMARKS.pt-BR.md).

## 🏗️ Arquitetura

```mermaid
flowchart LR
    subgraph M["🧠 Master"]
        CLI["CLI shanks"]
        NN["HDFS NameNode"]
        RM["YARN ResourceManager"]
        JUP["Jupyter + PySpark"]
        PROM["Prometheus"]
        GRAF["Grafana"]
    end

    subgraph W1["💻 Worker 1"]
        DN1["DataNode"]
        NM1["NodeManager"]
    end

    subgraph W2["🎮 Worker 2 (GPU)"]
        DN2["DataNode"]
        NM2["NodeManager + CUDA"]
    end

    CLI -- "SSH: hosts, .env, docker compose" --> W1
    CLI -- "SSH" --> W2
    JUP -- "Spark no YARN" --> RM
    RM --> NM1 & NM2
    NN --> DN1 & DN2
    PROM -- "métricas JMX e do host" --> W1 & W2
    PROM --> GRAF
```

A CLI roda no master. Ela lê o inventário, escreve um bloco gerenciado no `/etc/hosts` de cada nó, ajusta a memória do YARN a cada máquina, distribui o `.env`, constrói as imagens onde faltam e roda o Docker Compose em todos os nós ao mesmo tempo. O fluxo completo está no [guia detalhado](docs/GUIDE.pt-BR.md#como-funciona).

## ⚡ Início rápido

> **Você precisa de:** duas ou mais máquinas Linux (Ubuntu, Debian, Raspbian ou Arch) que se enxerguem na rede, `sudo` em cada uma e Go 1.25 no master.

**1. Instale as dependências em todas as máquinas**

```bash
git clone https://github.com/ericsanto/S.H.A.N.K.S.git ~/S.H.A.N.K.S
cd ~/S.H.A.N.K.S && sudo ./install.sh   # Docker, Compose, ZeroTier, helper do sudoers
```

**2. Libere o SSH do master para os workers**

```bash
ssh-keygen -t rsa -b 4096 -f ~/.ssh/id_rsa
ssh-copy-id usuario@IP_DO_WORKER
```

**3. Descreva o cluster** em `config.local.yml`

```yaml
cluster:
  replication_factor: 1

  namenode:
    user: "eu"
    name: "master"
    ip: "10.10.0.10"
    yarn_limit: "4.0"      # GB de RAM que o YARN pode usar nesta máquina
    cpu: "2"               # vcores do YARN

  datanodes:
    - user: "eu"
      name: "datanode1"
      ip: "10.10.0.11"
      yarn_limit: "2.0"
      cpu: "2"
    - user: "eu"
      name: "datanode2"
      ip: "10.10.0.12"
      yarn_limit: "8.0"
      cpu: "4"
      gpu: true            # recebe a imagem CUDA

  storage:
    type: "hdfs"
```

**4. Compile a CLI e suba o cluster**

```bash
go build -o shanks .
sudo ./shanks start  --config ./config.local.yml
sudo ./shanks health --config ./config.local.yml
```

**5. Abra os painéis**

| O quê | Onde |
| --- | --- |
| HDFS NameNode | `http://IP_DO_MASTER:9870` |
| YARN ResourceManager | `http://IP_DO_MASTER:8088` |
| Jupyter (PySpark) | `http://IP_DO_MASTER:8888` |
| Grafana | `http://IP_DO_MASTER:3000` |
| Prometheus | `http://IP_DO_MASTER:9090` |

O primeiro `start` baixa e constrói a imagem base em cada nó, então vá pegar um café. Os próximos são rápidos.

## 🧰 Comandos

| Comando | O que faz |
| --- | --- |
| `shanks start` | Configura todos os nós e sobe o cluster inteiro. |
| `shanks health` | Abre o painel no terminal com o estado de cada nó. |
| `shanks stop` | Para todos os containers e **preserva** os dados do HDFS. |
| `shanks prune` | Remove containers, imagens e volumes. **Apaga os dados do HDFS.** |

Todos os comandos recebem `--config <arquivo>`.

## 🗺️ Roadmap

- [x] Bootstrap do cluster com um comando via SSH
- [x] HDFS + YARN no Hadoop 3.4
- [x] Jupyter com PySpark no YARN
- [x] Nós com GPU, CUDA, PyTorch e NCCL
- [x] Dashboards Prometheus + Grafana
- [x] Painel de saúde no terminal
- [ ] Rack awareness (um rack por local/região), com uma nova rodada de benchmarks para comparar com os resultados acima
- [ ] Tabelas **Apache Iceberg**, para uma experiência de lakehouse mais próxima do Databricks
- [ ] Rastreamento de experimentos com MLflow
- [ ] JupyterHub multiusuário
- [ ] Orquestração com Airflow
- [ ] Backup e restauração do HDFS
- [ ] Painel de uso de recursos por job
- [ ] Métricas do YARN no `shanks health`
- [x] Alvos do Prometheus gerados a partir do inventário

Quer algum desses antes? Abra uma issue ou mande um PR.

## 📚 Documentação

📈 **[Resultados completos e metodologia dos benchmarks](docs/BENCHMARKS.pt-BR.md)**: inventário do cluster, tabelas de TeraSort/TeraValidate/TestDFSIO, o teste de GPU e o plano com rack awareness.

O **[guia detalhado](docs/GUIDE.pt-BR.md)** cobre todo o resto: rede com ZeroTier, o que o `install.sh` altera, cada campo da configuração, portas, validação com TeraGen, persistência, solução de problemas, segurança e limitações conhecidas.

> ⚠️ O S.H.A.N.K.S é feito para laboratórios e redes confiáveis. Leia a [seção de segurança](docs/GUIDE.pt-BR.md#segurança) antes de expor um cluster a qualquer outra coisa.

## 🤝 Como contribuir

Issues e pull requests são bem-vindos, de correção de typo a funcionalidades do roadmap.

```bash
go mod download
go vet ./...
go test ./...
go build -o shanks .
```

Nunca versione IPs reais, arquivos `.env`, binários ou chaves.

Se o S.H.A.N.K.S te poupou um fim de semana de SSH, **deixe uma ⭐**. Isso ajuda muito o projeto a chegar em mais gente.

## 📄 Licença

O projeto ainda não declara uma licença: [`cli/backend/LICENSE`](cli/backend/LICENSE) está vazio. Até que uma licença válida seja adicionada, os direitos de reutilização não estão explícitos. Componentes de terceiros mantêm suas próprias licenças.
