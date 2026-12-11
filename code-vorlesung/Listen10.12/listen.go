package listen

import "fmt"

func Strings(){
	//Den gesamten String ausgeben
		s:= "Hello, World!"

		//Nur den zweiten Buschstaben ausgeben
		//d.h. den buchstaben an der Stelle 1 (da die Zählung bei 0 beginnt)
		fmt.Println(s[1])

		//Der Buchstabe a wurde eben als sein Ascii code ausgegeben
		//Jz als Buchstabe:
		fmt.Println(string(s[1]))

		//Ewtas an den String anhängen
		s = s + "!"
		fmt.Printf("%c/n", s[1])

		fmt.Println(s)

		//Einen Teilstring ausgeben
		fmt.Println(s[6:10])

	unc Listens() {
		l1:= []int{23,25,103,-20}
		var l2 []int

		fmt.Println(l1)
		fmt.Println(l2)
		//Ein einzelnes Element ausgeben

}
