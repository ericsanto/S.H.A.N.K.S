<div align="center">

<img src="docs/assets/banner.png" alt="S.H.A.N.K.S banner" width="640">

### Turn the old PCs in your closet into a Hadoop + Spark cluster with one command.

[![Website](https://img.shields.io/badge/website-shanks--distributed--lab-7D56F4?logo=googlechrome&logoColor=white)](https://shanks-distributed-lab.ericjesus403.chatgpt.site/)
[![Benchmarks](https://img.shields.io/badge/benchmarks-18%20nodes%20%C2%B7%206%20countries-02BF87)](docs/BENCHMARKS.pt-BR.md)
[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)](go.mod)
[![Hadoop](https://img.shields.io/badge/Hadoop-3.4-66CCFF?logo=apachehadoop&logoColor=black)](https://hadoop.apache.org/)
[![PySpark](https://img.shields.io/badge/PySpark-3.5-E25A1C?logo=apachespark&logoColor=white)](https://spark.apache.org/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)](https://docs.docker.com/compose/)
[![Grafana](https://img.shields.io/badge/Grafana-dashboards-F46800?logo=grafana&logoColor=white)](https://grafana.com/)
[![License: not specified](https://img.shields.io/badge/license-not%20specified-lightgrey)](cli/backend/LICENSE)
[![PRs welcome](https://img.shields.io/badge/PRs-welcome-brightgreen)](#-contributing)

🌐 **[Website](https://shanks-distributed-lab.ericjesus403.chatgpt.site/)** · 📈 **[Benchmarks](docs/BENCHMARKS.pt-BR.md)** · **English** · [Português](README.pt-BR.md)

</div>

---

Setting up a real Hadoop cluster usually means a weekend of SSH sessions, XML files and `/etc/hosts` edits on every machine. **S.H.A.N.K.S** does it for you: describe your machines in a small YAML file, run `shanks start`, and you get **HDFS, YARN, PySpark, Jupyter, Prometheus and Grafana** running across all of them in Docker.

It was built for home labs, university labs and anyone who wants to learn distributed data engineering on real hardware instead of a single-node sandbox.

> 🌍 **Tested for real:** an 18-machine cluster spanning **6 countries**: 9 Raspberry Pis, 2 laptops (one with an RTX 3050) and AWS VMs in India, Australia, Japan, the UK, Canada and the US, all joined over ZeroTier. [See the results ↓](#-tested-on-18-machines-across-6-countries)

<div align="center">
  <img src="docs/assets/health-tui.gif" alt="shanks health: terminal dashboard showing every node of the cluster" width="900">
  <br>
  <sub><code>shanks health</code>: every node, its containers, CPU, RAM and HDFS usage, live in your terminal (sample data shown).</sub>
</div>

<!--
  TODO: add a recording of a real `shanks start` here. See docs/RECORDING.md.
<div align="center">
  <img src="docs/assets/demo-start.gif" alt="shanks start bringing up a cluster" width="900">
</div>
-->

## ✨ Why S.H.A.N.K.S?

| | |
| --- | --- |
| 🚀 **One command** | `shanks start` configures hosts, builds images and starts every node in parallel over SSH. |
| 🖥️ **Any machine you have** | Laptops, desktops, Raspberry Pis, cloud VMs. Machines on different networks, even different continents, join through ZeroTier. |
| 🐘 **Real Hadoop, not a toy** | HDFS (NameNode + DataNodes) and YARN (ResourceManager + NodeManagers) on Hadoop 3.4. |
| ⚡ **Spark + Jupyter ready** | A Jupyter server with PySpark 3.5 already talking to YARN. Open a notebook and submit jobs. |
| 🎮 **GPU aware** | Mark a node with `gpu: true` and it gets a CUDA 12.6 image with PyTorch and NCCL for distributed training. |
| 📊 **Observability included** | Prometheus, JMX and Node Exporters, plus pre-built Grafana dashboards for HDFS, YARN and the cluster. |
| 🩺 **Terminal health panel** | `shanks health` shows the state of every node without opening a browser. |
| 💾 **Your data survives** | HDFS lives in Docker volumes. `stop` and `start` again and everything is still there. |

## 🌍 Tested on 18 machines across 6 countries

<div align="center">
  <img src="docs/assets/cluster-map.gif" alt="Animated map: 18 nodes in Brazil, India, Australia, Japan, UK, Canada and USA joining the master over ZeroTier" width="900">
</div>

S.H.A.N.K.S was put through a full benchmark round in October 2026 on a deliberately messy cluster: different CPUs, ARM and x86, home internet and cloud, two Brazilian cities and five other countries.

| Machines | Where | Role |
| --- | --- | --- |
| 1 desktop | Lagarto, Brazil | Master (NameNode, ResourceManager, Jupyter, Grafana) |
| 9 Raspberry Pis (ARM64) | Aracaju, Brazil | DataNode + NodeManager |
| 2 laptops, one with an **RTX 3050** | Lagarto, Brazil | DataNode + NodeManager (GPU node) |
| 6 AWS VMs (2 vCPU, 4 GB) | 🇮🇳 India · 🇦🇺 Australia · 🇯🇵 Japan · 🇬🇧 UK · 🇨🇦 Canada · 🇺🇸 USA | DataNode + NodeManager |

**18 live DataNodes · 2.39 TB of HDFS · 64 GiB and 44 vcores for YARN**

<div align="center">
  <img src="docs/assets/hdfs-18-datanodes.png" alt="HDFS NameNode: 18 live nodes, 0 dead, 2.39 TB configured" width="800">
  <br><sub>HDFS NameNode: 18 live DataNodes, 0 dead.</sub>
</div>

### Results

> 📈 Full tables and methodology: **[docs/BENCHMARKS.pt-BR.md](docs/BENCHMARKS.pt-BR.md)**

| Workload | Result |
| --- | --- |
| **TeraSort 5 GB** | 18 min 34 s with 1 reducer → **5 min 35 s with 17 reducers (3.3× faster)** |
| TeraSort 10 GB | 12 min 36 s → 8 min 49 s with 17 reducers (1.4× faster) |
| TeraSort 20 GB | 36 min 31 s with 1 reducer, 37 min 58 s with 17 (no gain at this size) |
| TeraValidate 20 GB | 32 min 51 s on 1 file → **4 min 25 s on 17 files (7.4× faster)** |
| TestDFSIO write 10 GB | 69.5 s wall clock (~144 MB/s across the cluster) |
| **GPU from Jupyter** | Notebook → Spark on YARN → PyTorch/CUDA on the RTX 3050: **~3.76 TFLOP/s FP32** sustained for 4 minutes, result saved to HDFS |

<div align="center">
  <img src="docs/assets/grafana-terasort-network.gif" alt="Grafana: network traffic of every node over ZeroTier during TeraSort 5 GB" width="900">
  <br><sub>Grafana during TeraSort 5 GB: every stripe is one machine receiving data over ZeroTier.</sub>
  <br><br>
  <img src="docs/assets/grafana-yarn-containers.gif" alt="Grafana: YARN containers allocated on each node" width="900">
  <br><sub>YARN containers allocated on each NodeManager during the same job.</sub>
</div>

These are single runs with HDFS replication 1, not a controlled benchmark. **Rack awareness was not enabled:** Hadoop saw all 18 machines as one `/default-rack`, even though they sit on different continents, so it had no idea which nodes were close to each other. The next round of tests will repeat these workloads with rack awareness turned on, to measure whether topology-aware placement makes a difference. They show what the tool can do on hardware you already have, including where a cluster spread over continents hits its limits. Full numbers and methodology are in [docs/BENCHMARKS.pt-BR.md](docs/BENCHMARKS.pt-BR.md).

## 🏗️ Architecture

```mermaid
flowchart LR
    subgraph M["🧠 Master"]
        CLI["shanks CLI"]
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
    JUP -- "Spark on YARN" --> RM
    RM --> NM1 & NM2
    NN --> DN1 & DN2
    PROM -- "JMX + node metrics" --> W1 & W2
    PROM --> GRAF
```

The CLI runs on the master. It reads your inventory, writes a managed block into `/etc/hosts` on every node, sizes YARN memory to each machine, distributes the `.env`, builds the images where they are missing and runs Docker Compose on all nodes at once. The full flow is in the [detailed guide](docs/GUIDE.pt-BR.md#como-funciona).

## ⚡ Quickstart

> **You need:** two or more Linux machines (Ubuntu, Debian, Raspbian or Arch) that can reach each other, `sudo` on each, and Go 1.25 on the master.

**1. Install the dependencies on every machine**

```bash
git clone https://github.com/ericsanto/S.H.A.N.K.S.git ~/S.H.A.N.K.S
cd ~/S.H.A.N.K.S && sudo ./install.sh   # Docker, Compose, ZeroTier, sudoers helper
```

**2. Let the master reach the workers over SSH**

```bash
ssh-keygen -t rsa -b 4096 -f ~/.ssh/id_rsa
ssh-copy-id user@WORKER_IP
```

**3. Describe your cluster** in `config.local.yml`

```yaml
cluster:
  replication_factor: 1

  namenode:
    user: "me"
    name: "master"
    ip: "10.10.0.10"
    yarn_limit: "4.0"      # GB of RAM YARN may use on this machine
    cpu: "2"               # YARN vcores

  datanodes:
    - user: "me"
      name: "datanode1"
      ip: "10.10.0.11"
      yarn_limit: "2.0"
      cpu: "2"
    - user: "me"
      name: "datanode2"
      ip: "10.10.0.12"
      yarn_limit: "8.0"
      cpu: "4"
      gpu: true            # gets the CUDA image

  storage:
    type: "hdfs"
```

**4. Build the CLI and start the cluster**

```bash
go build -o shanks .
sudo ./shanks start  --config ./config.local.yml
sudo ./shanks health --config ./config.local.yml
```

**5. Open the dashboards**

| What | Where |
| --- | --- |
| HDFS NameNode | `http://MASTER_IP:9870` |
| YARN ResourceManager | `http://MASTER_IP:8088` |
| Jupyter (PySpark) | `http://MASTER_IP:8888` |
| Grafana | `http://MASTER_IP:3000` |
| Prometheus | `http://MASTER_IP:9090` |

The first `start` downloads and builds the base image on every node, so grab a coffee. Later starts are fast.

## 🧰 Commands

| Command | What it does |
| --- | --- |
| `shanks start` | Configures every node and brings the whole cluster up. |
| `shanks health` | Opens the terminal dashboard with the state of each node. |
| `shanks stop` | Stops all containers and **keeps** your HDFS data. |
| `shanks prune` | Removes containers, images and volumes. **Deletes HDFS data.** |

All commands take `--config <file>`.

## 🗺️ Roadmap

- [x] One-command cluster bootstrap over SSH
- [x] HDFS + YARN on Hadoop 3.4
- [x] Jupyter with PySpark on YARN
- [x] GPU nodes with CUDA, PyTorch and NCCL
- [x] Prometheus + Grafana dashboards
- [x] Terminal health panel
- [ ] Rack awareness (one rack per site/region), plus a new benchmark round to compare with the results above
- [ ] **Apache Iceberg** tables, for a lakehouse experience closer to Databricks
- [ ] MLflow experiment tracking
- [ ] Multi-user JupyterHub
- [ ] Airflow orchestration
- [ ] HDFS backup and restore
- [ ] Per-job resource usage dashboard
- [ ] YARN metrics in `shanks health`
- [x] Prometheus targets generated from the inventory

Want one of these sooner? Open an issue or send a PR.

## 📚 Documentation

📈 **[Full benchmark results and methodology (PT-BR)](docs/BENCHMARKS.pt-BR.md)**: cluster inventory, TeraSort/TeraValidate/TestDFSIO tables, the GPU test and the rack awareness plan.

The **[detailed guide (PT-BR)](docs/GUIDE.pt-BR.md)** covers everything else: networking with ZeroTier, what `install.sh` changes, every config field, ports, validation with TeraGen, persistence, troubleshooting, security notes and known limitations.

> ⚠️ S.H.A.N.K.S is meant for labs and trusted networks. Read the [security section](docs/GUIDE.pt-BR.md#segurança) before exposing a cluster to anything else.

## 🤝 Contributing

Issues and pull requests are welcome, from typo fixes to new features on the roadmap.

```bash
go mod download
go vet ./...
go test ./...
go build -o shanks .
```

Please never commit real IPs, `.env` files, binaries or keys.

If S.H.A.N.K.S saved you a weekend of SSH sessions, **leave a ⭐**. It really helps the project reach more people.

## 📄 License

No project license is currently declared: [`cli/backend/LICENSE`](cli/backend/LICENSE) is empty. Until a valid license is added, reuse rights are not explicitly granted. Third-party components keep their own licenses.
