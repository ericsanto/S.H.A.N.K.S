#!/bin/bash

source functions.sh

source hadoop-env.sh

source cluster-config.sh

source yarn-env.sh

if [ "$STORAGE_TYPE" = "hdfs" ]; then
    mkdir -p "$HADOOP_HOME/hdfs/datanode"
    chown hadoop:hadoop "$HADOOP_HOME/hdfs/datanode"

    echo "Iniciando DataNode..."
    hdfs --daemon start datanode
fi

echo "Iniciando NodeManager..."
yarn --daemon start nodemanager

tail -f /dev/null
