# Benchmarks: cluster de 18 máquinas em 6 países

Resumo dos experimentos de 4 e 5 de outubro de 2026, extraído do relatório técnico *"SHANKS e a criação de clusters de processamento distribuído"* (Éric Santos). O relatório completo traz 375 prints comentados do Grafana, YARN e HDFS.

> Execuções únicas, sem repetições controladas, com **replicação 1 no HDFS** e **sem rack awareness**. Os números mostram o comportamento desse cluster nessas rodadas e não devem ser lidos como capacidade estatística da ferramenta.

## Rack awareness: não usado nesta rodada

Nenhum script de topologia foi configurado. O Hadoop colocou as 18 máquinas no mesmo `/default-rack`, então tratou uma Raspberry Pi em Aracaju e uma VM no Japão como igualmente "próximas". Por isso, os contadores *rack-local* dos jobs não significam proximidade física e não evitaram tráfego internacional.

**Próximos testes:** a mesma bateria (TeraGen, TeraSort, TeraValidate, TestDFSIO) será repetida com rack awareness ativado, agrupando os nós por local (por exemplo `/br/lagarto`, `/br/aracaju`, `/aws/asia`, `/aws/europa`, `/aws/america`). O objetivo é medir se a localidade por rack muda o tempo dos jobs, o tráfego entre regiões e o comportamento com 17 reducers em 20 GB.

## O cluster

| Nó | Máquina | Local | YARN (GiB) | vcores | GPU |
| --- | --- | --- | :---: | :---: | :---: |
| master | Desktop principal | Lagarto–SE, Brasil | 6 | 4 | — |
| datanode1 | VM AWS | Índia | 3 | 2 | — |
| datanode2 | VM AWS | Austrália | 3 | 2 | — |
| datanode3 | VM AWS | Japão | 3 | 2 | — |
| datanode4 | VM AWS | Reino Unido | 3 | 2 | — |
| datanode5 | VM AWS | Canadá | 3 | 2 | — |
| datanode6 a datanode14 | 9 Raspberry Pi (ARM64) | Aracaju–SE, Brasil | 3 cada | 2 cada | — |
| datanode15 | Notebook | Lagarto–SE, Brasil | 8 | 8 | RTX 3050 6 GB Laptop |
| datanode16 | Notebook | Lagarto–SE, Brasil | 3 | 2 | — |
| datanode17 | VM AWS | EUA | 3 | 2 | — |

- As VMs AWS rodam Ubuntu 24.04 com 2 vCPUs, 4 GB de RAM e 40 GB de disco.
- Rede: todos os nós conectados por **ZeroTier**.
- Total para o YARN: **64 GiB e 44 vcores** (limites de agendamento, não RAM livre).
- HDFS: **18 DataNodes vivos** (a master também armazena blocos), **2,39 TB** configurados.
- Software: Hadoop 3.4.0, Spark 3.5.3 no YARN, Prometheus + Grafana.

![HDFS NameNode com 18 nós vivos](assets/hdfs-18-datanodes.png)

## TeraGen, TeraSort e TeraValidate

Volumes em GB decimais (registros de 100 bytes). Tempos do campo `real` do `time`.

| Volume | TeraGen | TeraSort 1 reducer | TeraSort 17 reducers | TeraValidate (saída de 1 reducer) | TeraValidate (saída de 17 reducers) |
| --- | --- | --- | --- | --- | --- |
| 5 GB | 2 min 19 s | 18 min 34 s | **5 min 35 s** | 10 min 58 s | **1 min 57 s** |
| 10 GB | 1 min 16 s | 12 min 36 s | **8 min 49 s** | 1 min 46 s ¹ | 3 min 37 s |
| 20 GB | 2 min 33 s | 36 min 31 s | 37 min 58 s | 32 min 51 s | **4 min 25 s** |

¹ Duração exibida pelo YARN, não pelo `time`.

**O que os números mostram**

- Com 17 reducers, o TeraSort ficou **3,3× mais rápido em 5 GB** e **1,4× em 10 GB**. Em 20 GB foi cerca de 4% mais lento: mais reducers não é sempre melhor quando o custo de comunicação e os nós lentos entram na conta.
- Dividir a saída em 17 arquivos acelerou a validação em até **7,4×** (20 GB), porque ela passa a ser lida em paralelo.
- O shuffle acompanhou o volume de entrada: cerca de 5,2, 10,4 e 20,8 GB.
- No TeraSort de 10 GB com 17 reducers houve um `BlockMissingException` ligado a um DataNode no Reino Unido. Com replicação 1, uma queda temporária de um nó afeta os blocos que só ele tem. O job terminou com sucesso após novas tentativas.

![Grafana: tráfego de rede durante o TeraSort de 5 GB](assets/grafana-terasort-network.png)

![Grafana: containers YARN alocados por nó](assets/grafana-yarn-containers.png)

## TestDFSIO

| Operação | Volume | Throughput (MiB/s) | Média IO (MiB/s) | Tempo real | Taxa lógica |
| --- | --- | :---: | :---: | :---: | :---: |
| Escrita | 5 GB | 79,30 | 109,04 | 93,9 s | ~53 MB/s |
| Leitura | 5 GB | 5,13 | 68,55 | 174,7 s | ~29 MB/s |
| Escrita | 10 GB | 84,24 | 156,43 | 69,5 s | ~144 MB/s |

A grande diferença entre throughput e média de IO na leitura indica tarefas com velocidades muito diferentes, o esperado num cluster que mistura Raspberry Pi, notebooks e VMs em outros continentes.

## GPU pelo Jupyter (Spark no YARN + PyTorch/CUDA)

Do Jupyter, uma `SparkSession` com `master=yarn` executou um benchmark FP32 num executor com uma GPU, que o YARN agendou no **datanode15 (RTX 3050 6 GB Laptop)**.

- Carga: multiplicação de matrizes 4096 × 4096 em float32 (TF32 desligado), cerca de 60 s por tarefa, 4 tarefas.
- **6.590 multiplicações em 241 s de cálculo → ~3,76 TFLOP/s FP32** (3,65 a 3,81 por tarefa).
- `nvidia-smi` mostra 100% de utilização durante o cálculo e a GPU liberada no fim.
- O resultado foi gravado em JSON no HDFS (`/user/jovyan/benchmarks`), com os event logs do Spark também no HDFS.

É uma validação de integração ponta a ponta (notebook → YARN → GPU remota → HDFS). Treino distribuído em várias GPUs é o próximo passo.

## O que falta para um benchmark reprodutível

A rodada com rack awareness descrita acima, repetições de cada cenário, especificações de hardware de cada máquina, velocidades de disco e rede, versões das imagens Docker e logs por tentativa.
