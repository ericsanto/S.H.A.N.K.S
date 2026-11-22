# Launch notes

## Suggested GitHub topics

GitHub accepts up to 20 repository topics. This focused set covers the stack and the intended audience:

`go`, `golang`, `hadoop`, `apache-spark`, `pyspark`, `docker`, `ssh`, `distributed-systems`, `big-data`, `data-engineering`, `homelab`, `jupyter`, `prometheus`, `grafana`, `terminal-ui`

## r/dataengineering

**Title**

I built a Go CLI that turns a few Linux machines into a Hadoop + Spark lab

**Post**

I have been building S.H.A.N.K.S, an experimental Go CLI for running a small distributed data lab on ordinary PCs or VMs. A YAML inventory defines the master and workers; the CLI connects over SSH and starts Docker Compose on each host.

The current stack includes Hadoop 3.4 (HDFS/YARN), Spark 3.5.3, Jupyter with PySpark, Prometheus, Grafana, and a terminal health view. It is aimed at learning and home labs, not production. The next steps are Iceberg, MLflow, JupyterHub, and Airflow.

Repository: https://github.com/ericsanto/S.H.A.N.K.S

I would especially value feedback on the cluster bootstrap flow, the configuration model, and which failure cases would make useful lab exercises.

## LinkedIn

Estou desenvolvendo o S.H.A.N.K.S, uma CLI em Go para montar um laboratório distribuído de dados com PCs comuns ou VMs.

Um inventário YAML descreve master e workers; a CLI usa SSH e Docker Compose para subir Hadoop 3.4, YARN, Spark 3.5.3, Jupyter com PySpark, Prometheus e Grafana. Há também uma TUI para acompanhar a saúde dos nós.

O foco é estudo e homelab, não produção. No roadmap: Apache Iceberg, MLflow, JupyterHub e Airflow.

Código e documentação: https://github.com/ericsanto/S.H.A.N.K.S

#golang #dataengineering #hadoop #spark #opensource
