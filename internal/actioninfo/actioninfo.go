package actioninfo

import "fmt"

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, s := range dataset {
		err := dp.Parse(s)
		if err != nil {
			fmt.Println(err)
			continue
		}
	}
	info, err := dp.ActionInfo()
	if err != nil {
		fmt.Println(err)
	}
	fmt.Print(info)
}
