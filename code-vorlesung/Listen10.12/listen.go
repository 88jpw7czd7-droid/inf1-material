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
		fmt.Printf("%c/n", s[1])

		fmt.Println(s)
}
