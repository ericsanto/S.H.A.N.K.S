#!/bin/bash

source functions.sh

source hadoop-env.sh

source cluster-config.sh

source yarn-env.sh


if [ "$STORAGE_TYPE" = "hdfs" ]; then
    mkdir -p "$HADOOP_HOME/hdfs/namenode"

    if [ ! -d "$HADOOP_HOME/hdfs/namenode/current" ]; then
        hdfs namenode -format
    fi

    mkdir -p "$HADOOP_HOME/hdfs/datanode"

    echo "Iniciando NameNode..."
    hdfs --daemon start namenode
fi

echo "Iniciando ResourceManager..."
yarn --daemon start resourcemanager

echo "Iniciando NodeManager..."
yarn --daemon start nodemanager

if [ "$STORAGE_TYPE" = "hdfs" ]; then
    echo "Iniciando DataNode..."
    hdfs --daemon start datanode
fi

tail -f /dev/null
