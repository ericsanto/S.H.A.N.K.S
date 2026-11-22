package main

import (
	"log"

	tea "charm.land/bubbletea/v2"
	"github.com/ericsanto/S.H.A.N.K.S/tui"
)

func main() {
	model := tui.Model{
		HDFSGeral: tui.HDFS{
			HDFSTotal:          "1.8 TB",
			HDFSUsed:           "612 GB",
			HDFSUsedPercentage: "33.2%",
		},
		NodesHealth: []tui.NodeHealth{
			{
				Name:            "master",
				DockerStatus:    "RUNNING",
				CPU:             "12.4%",
				RAMUsed:         "5.2",
				RAMTotal:        "16",
				HDFS:            tui.HDFS{HDFSTotal: "512", HDFSUsed: "170", HDFSUsedPercentage: "33.2%"},
				YARNStatus:      "RUNNING",
				YARNMemoryUsed:  "2.0",
				YARNMemoryTotal: "6.0",
				Containers:      "2",
			},
			{
				Name:            "worker-01",
				DockerStatus:    "RUNNING",
				CPU:             "38.7%",
				RAMUsed:         "6.8",
				RAMTotal:        "16",
				HDFS:            tui.HDFS{HDFSTotal: "640", HDFSUsed: "214", HDFSUsedPercentage: "33.4%"},
				YARNStatus:      "RUNNING",
				YARNMemoryUsed:  "3.4",
				YARNMemoryTotal: "8.0",
				Containers:      "3",
			},
			{
				Name:            "worker-02",
				DockerStatus:    "RUNNING",
				CPU:             "24.1%",
				RAMUsed:         "4.9",
				RAMTotal:        "12",
				HDFS:            tui.HDFS{HDFSTotal: "640", HDFSUsed: "228", HDFSUsedPercentage: "35.6%"},
				YARNStatus:      "RUNNING",
				YARNMemoryUsed:  "2.8",
				YARNMemoryTotal: "6.0",
				Containers:      "2",
			},
		},
	}

	if _, err := tea.NewProgram(model).Run(); err != nil {
		log.Fatal(err)
	}
}
