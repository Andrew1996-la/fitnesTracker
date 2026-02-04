package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, step := range dataset {
		err := dp.Parse(step)
		if err != nil {
			log.Println(err)
			continue
		}

		v, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}
		fmt.Println(v)
	}
}
