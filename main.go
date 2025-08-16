package TaskManger

import "fmt"

func main() {
	fmt.Println("Welcome to TaskManger")
	taskMenu()

}

func taskMenu() {
	var choose int
	fmt.Println("Выберите что хотите сделать")
	fmt.Println("1.Cоздать задачу")
	fmt.Println("2.Изменить статус задачи")
	fmt.Println("3.Удалить задачу")
	fmt.Println("4.Выйти из программы")
	fmt.Scan(&choose)
	switch choose {
	case 1:

	}
}
