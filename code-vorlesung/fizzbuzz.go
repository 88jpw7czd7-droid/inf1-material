import "fmt"

func main() {
		fizzbuzz()
	}

func fizzbuzz(){
	for i := 1; i <= 10; i++ {
		if i%3 == 0 && i%5 == 0 {
			fmt.Println("FizzBuzz")
			continue
		}else if i%3 == 0{
			fmt.Println("fizz")
		} else if i%5 == 0 {
			fmt.Println("Buzz")
		}else {

		}
	}
}