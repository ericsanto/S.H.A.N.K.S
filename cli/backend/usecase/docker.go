package usecase

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/ericsanto/S.H.A.N.K.S/cli/backend/models"
)

func CreateDockerfile(config models.Cluster) error {
	if err := validateStorageConfig(config); err != nil {
		return err
	}

	chanErrors := make(chan error, len(config.Datanodes)+1)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()

		dockerComposeFileMaster := createMasterCompose(config)

		if err := os.WriteFile("new_cluster/master/docker-compose.master.yml", []byte(dockerComposeFileMaster), 0644); err != nil {
			chanErrors <- err
			return
		}
	}()

	privateKeyPath, err := getPathPrivateKey()
	if err != nil {
		return fmt.Errorf("não foi possível localizar a chave SSH: %w", err)
	}

	const createWorkerComposeCommand = `mkdir -p "$HOME/S.H.A.N.K.S/new_cluster/worker" && cat > "$HOME/S.H.A.N.K.S/new_cluster/worker/docker-compose.worker.yml"`

	for _, datanode := range config.Datanodes {
		if datanode == nil {
			return fmt.Errorf("datanode inválido na configuração")
		}

		wg.Add(1)
		go func(datanode *models.Datanode) {
			defer wg.Done()

			dockerComposeFile := createWorkerCompose(*datanode, config)

			if _, err := runSSHCommandBuffer(
				datanode.IP,
				"22",
				datanode.User,
				privateKeyPath,
				createWorkerComposeCommand,
				dockerComposeFile,
			); err != nil {
				chanErrors <- fmt.Errorf("não foi possível criar o docker-compose.worker.yml no datanode %s: %w", datanode.Name, err)
			}
		}(datanode)

	}

	wg.Wait()
	close(chanErrors)

	for err := range chanErrors {
		if err != nil {
			return fmt.Errorf("erro ao criar arquivos docker-compose: %w", err)
		}
	}

	return nil
}

func createWorkerCompose(datanode models.Datanode, config models.Cluster) string {
	baseImage, _ := mlImageConfig(datanode.GPU)
	gpuConfig := ""
	if datanode.GPU {
		gpuConfig = `      NVIDIA_DRIVER_CAPABILITIES: compute,utility
    deploy:
      resources:
        reservations:
          devices:
            - driver: nvidia
              count: 1
              capabilities: [gpu]
`
	}

	workerVolumes := ""
	volumes := ""
	storageServices := ""
	if storageType(config.Storage) == "hdfs" {
		workerVolumes = `    volumes:
      - datanode_data:/home/hadoop/hadoop/hdfs/datanode
`
		volumes = `
volumes:
  datanode_data:
`
	} else if storageMachineEnabled(config.Storage, datanode.Name) {
		storageServices = rustFSService(config, datanode.Name)
		volumes = `
volumes:
  rustfs_data:
`
	}

	return fmt.Sprintf(`
services:
  worker:
    build:
      context: ..
      dockerfile: worker/Dockerfile.worker
      args:
        SHANKS_BASE_IMAGE: %s
    container_name: &DATANODE_NAME %s
    env_file: ../../.env
    network_mode: "host"
    hostname: *DATANODE_NAME
    environment:
      SPARK_WORKER_MEMORY: "%s"
      STORAGE_TYPE: "%s"
      HADOOP_OPTIONAL_TOOLS: hadoop-aws
%s%s

  node-exporter-worker:
    image: prom/node-exporter
    network_mode: service:worker

%s%s`, baseImage, datanode.Name, datanode.SparkLimit, storageType(config.Storage), gpuConfig, workerVolumes, storageServices, volumes)
}

func createMasterCompose(config models.Cluster) string {
	baseImage, _ := mlImageConfig(config.Namenode.GPU)
	masterRuntimeConfig := fmt.Sprintf(`    environment:
      STORAGE_TYPE: "%s"
      HADOOP_OPTIONAL_TOOLS: hadoop-aws
`, storageType(config.Storage))
	if config.Namenode.GPU {
		masterRuntimeConfig += `      NVIDIA_DRIVER_CAPABILITIES: compute,utility
    deploy:
      resources:
        reservations:
          devices:
            - driver: nvidia
              count: 1
              capabilities: [gpu]
`
	}

	masterVolumes := ""
	storageServices := ""
	storageVolumes := ""
	if storageType(config.Storage) == "s3" {
		if storageMachineEnabled(config.Storage, config.Namenode.Name) {
			storageServices = rustFSService(config, config.Namenode.Name)
			storageVolumes = "  rustfs_data:\n"
		}
	} else {
		masterVolumes = `      - namenode_data:/home/hadoop/hadoop/hdfs/namenode
      - namenode_data_datanode:/home/hadoop/hadoop/hdfs/datanode
`
		storageVolumes = `  namenode_data:
  namenode_data_datanode:
`
	}

	return fmt.Sprintf(`
services:
%s  master:
    build:
      context: ..
      dockerfile: master/Dockerfile.master
      args:
        SHANKS_BASE_IMAGE: %s
    hostname: master
    container_name: hadoop-master
    network_mode: host
    env_file: ../../.env
%s    volumes:
%s      - hadoop_conf:/home/hadoop/hadoop/etc/hadoop
      - ./topology.data:/home/hadoop/hadoop/etc/hadoop/topology.data:ro

  jupyter:
    image: shanks-jupyter:ml311
    build:
      context: ..
      dockerfile: jupyter/Dockerfile.jupyter
    container_name: shanks-jupyter
    network_mode: host
    env_file: ../../.env
    environment:
      HADOOP_CONF_DIR: /etc/hadoop/conf
      YARN_CONF_DIR: /etc/hadoop/conf
      SPARK_CONF_DIR: /home/jovyan/spark-conf
      PYSPARK_PYTHON: /opt/shanks-venv/bin/python
      PYSPARK_DRIVER_PYTHON: /opt/conda/envs/shanks311/bin/python
      SPARK_LOCAL_IP: %s
    volumes:
      - hadoop_conf:/etc/hadoop/conf:ro
      - notebooks:/home/jovyan/work
      - /etc/hosts:/etc/hosts:ro
      - ../jupyter/start-jupyter.sh:/opt/shanks/start-jupyter.sh:ro
    command: ["bash", "/opt/shanks/start-jupyter.sh"]
    depends_on:
      - master

  prometheus:
    image: prom/prometheus
    container_name: prometheus
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml
    network_mode: host

  grafana:
    image: grafana/grafana
    container_name: grafana
    volumes:
      - grafana:/var/lib/grafana
      - ../grafana/provisioning:/etc/grafana/provisioning
      - ../grafana/files:/var/lib/grafana/files
      - ../grafana/datasources:/etc/grafana/provisioning/datasources
    depends_on:
      - prometheus
    network_mode: host

  node-exporter-master:
    image: prom/node-exporter
    container_name: exporter-master
    network_mode: service:master
volumes:
  grafana:
%s  hadoop_conf:
  notebooks:`, storageServices, baseImage, masterRuntimeConfig, masterVolumes, config.Namenode.IP, storageVolumes)
}

func storageType(storage models.Storage) string {
	storageType := strings.ToLower(strings.TrimSpace(storage.Type))
	if storageType == "s3" {
		return "s3"
	}

	return "hdfs"
}

func storageMachineEnabled(storage models.Storage, machine string) bool {
	for _, configuredMachine := range storage.Machines {
		if strings.EqualFold(strings.TrimSpace(configuredMachine), strings.TrimSpace(machine)) {
			return true
		}
	}

	return false
}

func rustFSService(config models.Cluster, machine string) string {
	var extraHosts strings.Builder
	for index, storageMachine := range config.Storage.Machines {
		ip := machineIP(config, storageMachine)
		if ip != "" {
			fmt.Fprintf(&extraHosts, "      - \"rustfs%d:%s\"\n", index, ip)
		}
	}

	lastNode := len(config.Storage.Machines) - 1
	topology := fmt.Sprintf("http://rustfs{0...%d}:9000/data", lastNode)

	return fmt.Sprintf(`  rustfs-permissions:
    image: alpine:3.22
    container_name: rustfs-permissions-%s
    user: root
    command: chown -R 10001:10001 /data
    volumes:
      - rustfs_data:/data

  rustfs:
    image: rustfs/rustfs:latest
    container_name: rustfs-%s
    hostname: %s
    network_mode: host
    security_opt:
      - no-new-privileges:true
    depends_on:
      rustfs-permissions:
        condition: service_completed_successfully
    env_file: ../../.env
    environment:
      RUSTFS_VOLUMES: "%s"
      RUSTFS_ADDRESS: "0.0.0.0:9000"
      RUSTFS_CONSOLE_ADDRESS: "0.0.0.0:9001"
      RUSTFS_CONSOLE_ENABLE: "true"
      RUSTFS_ACCESS_KEY: "${RUSTFS_ACCESS_KEY:-shanks}"
      RUSTFS_SECRET_KEY: "${RUSTFS_SECRET_KEY:-shanksTeste123!}"
      RUSTFS_OBS_LOGGER_LEVEL: error
    extra_hosts:
%s    volumes:
      - rustfs_data:/data

`, machine, machine, machine, topology, extraHosts.String())
}

func machineIP(config models.Cluster, machine string) string {
	if strings.EqualFold(strings.TrimSpace(machine), strings.TrimSpace(config.Namenode.Name)) {
		return config.Namenode.IP
	}

	for _, datanode := range config.Datanodes {
		if datanode != nil && strings.EqualFold(strings.TrimSpace(machine), strings.TrimSpace(datanode.Name)) {
			return datanode.IP
		}
	}

	return ""
}

func validateStorageConfig(config models.Cluster) error {
	configuredType := strings.ToLower(strings.TrimSpace(config.Storage.Type))
	if configuredType == "" || configuredType == "hdfs" {
		return nil
	}
	if configuredType != "s3" {
		return fmt.Errorf("tipo de storage inválido %q: use hdfs ou s3", config.Storage.Type)
	}
	if len(config.Storage.Machines) < 2 {
		return fmt.Errorf("o RustFS distribuído requer ao menos duas máquinas em storage.machines")
	}
	if !storageMachineEnabled(config.Storage, config.Namenode.Name) {
		return fmt.Errorf("o namenode %q deve estar em storage.machines para expor o endpoint S3", config.Namenode.Name)
	}

	seen := make(map[string]struct{}, len(config.Storage.Machines))
	for _, machine := range config.Storage.Machines {
		normalizedMachine := strings.ToLower(strings.TrimSpace(machine))
		if normalizedMachine == "" {
			return fmt.Errorf("storage.machines contém um nome vazio")
		}
		if _, duplicated := seen[normalizedMachine]; duplicated {
			return fmt.Errorf("máquina %q duplicada em storage.machines", machine)
		}
		seen[normalizedMachine] = struct{}{}
		if machineIP(config, machine) == "" {
			return fmt.Errorf("máquina de storage %q não existe na topologia do cluster", machine)
		}
	}

	return nil
}

func mlImageConfig(gpu bool) (image, torchFlavor string) {
	if gpu {
		return "hadoop-base:ml311-cu126", "cu126"
	}

	return "hadoop-base:ml311-cpu", "cpu"
}
