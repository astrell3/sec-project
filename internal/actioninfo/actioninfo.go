package actioninfo

import (
	"log"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for i, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Printf("Ошибка парсинга данных '%s' (элемент %d): %v", data, i, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка в ходе выполнения программы (элемент %d): %v", i, err)
			continue
		}

		log.Println(info)
	}
}
