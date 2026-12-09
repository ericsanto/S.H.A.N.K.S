package models

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

type Cluster struct {
	Namenode          Namenode            `yaml:"namenode"`
	Datanodes         []*Datanode         `yaml:"datanodes"`
	Storage           Storage             `yaml:"storage"`
	ReplicationFactor int                 `yaml:"replication_factor"`
	Racks             map[string][]string `yaml:"racks"`
}

func (c *Cluster) CreateFileTopologyData(filePath string) error {

	// Verifica se o arquivo já existe
	if _, err := os.Stat(filePath); err == nil {
		// O arquivo existe, então vamos removê-lo
		err = os.Remove(filePath)
		if err != nil {
			return fmt.Errorf("erro ao remover o arquivo existente: %v", err)
		}
	} else if !os.IsNotExist(err) {
		// Se o erro não for "arquivo não existe", retornamos o erro
		return fmt.Errorf("erro ao verificar a existência do arquivo: %v", err)
	}

	arquivo, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("erro ao criar o arquivo: %v", err)
	}
	defer arquivo.Close() // Fecha o arquivo no final da função

	texto, err := c.createBufferRackMachines()
	if err != nil {
		return fmt.Errorf("erro ao criar o buffer de racks: %v", err)
	}
	_, err = arquivo.WriteString(texto)
	if err != nil {
		return fmt.Errorf("erro ao escrever no arquivo: %v", err)
	}

	return nil

}

func (c *Cluster) createBufferRackMachines() (string, error) {

	var stringBuffer strings.Builder

	for _, datanode := range c.Datanodes {
		if datanode.Rack != nil && *datanode.Rack != "" {
			stringBuffer.WriteString(datanode.IP + " " + c.resolveRackPath(*datanode.Rack) + "\n")
		}
	}

	if c.Namenode.Rack != nil && *c.Namenode.Rack != "" {
		stringBuffer.WriteString(c.Namenode.IP + " " + c.resolveRackPath(*c.Namenode.Rack) + "\n")
	}

	return stringBuffer.String(), nil

}

// resolveRackPath devolve o caminho completo do rack (ex.: "/br/lagarto")
// procurando o rack em todos os grupos de c.Racks. Cada nó gera uma única
// linha no topology.data: com várias linhas para o mesmo IP, o TableMapping
// do Hadoop guardaria só a última, e a ordem de um map em Go é aleatória.
func (c *Cluster) resolveRackPath(rack string) string {
	for _, group := range c.sortedRackGroups() {
		for _, candidate := range c.Racks[group] {
			if candidate == rack {
				return "/" + group + "/" + rack
			}
		}
	}

	return "/default-rack"
}

func (c *Cluster) sortedRackGroups() []string {
	groups := make([]string, 0, len(c.Racks))
	for group := range c.Racks {
		groups = append(groups, group)
	}
	sort.Strings(groups)

	return groups
}

// ValidateRacks garante que cada rack aparece em um único grupo de racks.
// Se o mesmo nome estivesse em dois grupos, o nó poderia cair em qualquer um.
func (c *Cluster) ValidateRacks() error {
	groupByRack := make(map[string]string)

	for _, group := range c.sortedRackGroups() {
		for _, rack := range c.Racks[group] {
			if other, ok := groupByRack[rack]; ok {
				return fmt.Errorf("o rack %q aparece nos grupos %q e %q; cada rack deve estar em um único grupo", rack, other, group)
			}
			groupByRack[rack] = group
		}
	}

	return nil
}

const DefaultReplicationFactor = 1

// NormalizeReplicationFactor aplica o padrão quando replication_factor não foi
// informado e garante que o valor seja compatível com o número de nós HDFS
// (a master também roda um DataNode, por isso conta como nó).
func (c *Cluster) NormalizeReplicationFactor() error {
	if c.ReplicationFactor == 0 {
		c.ReplicationFactor = DefaultReplicationFactor
	}

	if c.ReplicationFactor < 0 {
		return fmt.Errorf("replication_factor inválido (%d): o valor deve ser maior ou igual a 1", c.ReplicationFactor)
	}

	totalNodes := len(c.Datanodes) + 1
	if c.ReplicationFactor > totalNodes {
		return fmt.Errorf("o fator de replicação (%d) é maior que o número de nós disponíveis (%d). Reduza o fator de replicação ou adicione mais nós ao cluster", c.ReplicationFactor, totalNodes)
	}

	return nil
}
