package task

import (
	"fmt"
	"strings"
	"time"
)

func (t *Task) validate() error {
	titleLen := len(t.Title)
	if titleLen < 3 || titleLen > 80 {
		return fmt.Errorf("Titulo deve conter entre 3 e 80 caracteres")
	}

	if len(t.Description) > 500 {
		return fmt.Errorf("Descrição deve conter até no máximo 500 caracteres")
	}

	if len(t.Tags) > 10 {
		return fmt.Errorf("No máximo 10 tags")
	}

	for _, tag := range t.Tags {
		if strings.Contains(tag, " ") || (len(tag) < 2 || len(tag) > 20) {
			return fmt.Errorf("Cada tag deve conter entre 2 e 20 caracteres, sem espaços")
		}
	}

	if t.DueDate.Compare(time.Now()) < 0 {
		return fmt.Errorf("Data não pode ser no passado")
	}

	return nil
}
