package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

const filepath = "vacancies.json"

type Vacancy struct {
	Company string
	Grade   string
	Salary  int
}

func saveJson(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}

	data = append(data, '\n')

	return os.WriteFile(path, data, 0o600)
}

func loadJson[T any](path string) (T, error) {
	var out T
	data, err := os.ReadFile(path)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return out, err
	}
	return out, nil
}

func printVacancies(vacancies []Vacancy) {

	if len(vacancies) == 0 {
		fmt.Println("Список вакансий пуст!")
		return
	}

	for _, v := range vacancies {
		fmt.Printf("%s - %s - %d\n", v.Company, v.Grade, v.Salary)
	}
}

func main() {
	vacancies, err := loadJson[[]Vacancy](filepath)
	if err != nil {
		fmt.Println("Не удалось прочитать файл настроек!")
	}

	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		parts := strings.Fields(scanner.Text())
		if len(parts) == 0 {
			continue
		}

		switch parts[0] {
		case "add":
			if len(parts) != 4 {
				fmt.Printf("Неверное количество параметров, ожидается 3, было %d\n", len(parts)-1)
				continue
			}
			salary, err := strconv.Atoi(parts[3])
			if err != nil {
				fmt.Printf("Зарплата должна быть целым числом!")
				continue
			}

			if salary < 0 {
				fmt.Println("Зарплата должна быть положительной или нулевой!")
				continue
			}

			vacancies = append(vacancies, Vacancy{
				Company: parts[1],
				Grade:   parts[2],
				Salary:  salary,
			})

			err = saveJson(filepath, vacancies)
			if err != nil {
				fmt.Println("Ошибка сохранения JSON!")
			}

		case "list":
			printVacancies(vacancies)
		case "top":

			if len(parts) != 2 {
				fmt.Printf("Неверное количество параметров, ожидается 2, было %d\n", len(parts)-1)
				continue
			}
			count, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Printf("В топ N вакансий, N должна быть целым числом!")
				continue
			}

			if count <= 0 {
				fmt.Printf("В топ N вакансий, N должна быть больше нуля!")
				continue
			}

			sort.Slice(vacancies, func(i, j int) bool {
				return vacancies[i].Salary < vacancies[j].Salary
			})

			if count > len(vacancies) {
				count = len(vacancies)
			}

			printVacancies(vacancies[:count])
		default:
			fmt.Println("Неизвестная команда")
		}
	}
}
