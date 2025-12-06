package hangman

import "fmt"

func DisplayWelcomeMessage() {
	fmt.Println(`
  o         o                                        o          o                          
 <|>       <|>                                      <|\        /|>                         
 < >       < >                                      / \\o    o// \                         
  |         |      o__ __o/  \o__ __o     o__ __o/  \o/ v\  /v \o/     o__ __o/  \o__ __o  
  o__/_ _\__o     /v     |    |     |>   /v     |    |   <\/>   |     /v     |    |     |> 
  |         |    />     / \  / \   / \  />     / \  / \        / \   />     / \  / \   / \ 
 <o>       <o>   \      \o/  \o/   \o/  \      \o/  \o/        \o/   \      \o/  \o/   \o/ 
  |         |     o      |    |     |    o      |    |          |     o      |    |     |  
 / \       / \    <\__  / \  / \   / \   <\__  < >  / \        / \    <\__  / \  / \   / \ 
                                                |                                          
                                        o__     o                                          
                                        <\__ __/>                                          	
		`)
}

func DrawTurn(g *Game, letter string) {
	drawTurns(g.AttemptsLeft)
	drawState(g, letter)
}

func drawTurns(left int) {
	var turn string

	switch left {
	case 0:
		turn = `
	 _______
	|/      |
	|      (_)
	|      \|/
	|       |
	|      / \
	|
	|____________
	`
	case 1:
		turn = `
	 _______
	|/      |
	|      (_)
	|      \|/
	|       |
	|      
	|
	|____________
	`
	case 2:
		turn = `
	 _______
	|/      |
	|      (_)
	|       | 
	|			  |
	|      
	|
	|____________
	`
	case 3:
		turn = `
	 _______
	|/      |
	|      (_)
	|       
	|			  
	|      
	|____________
	`
	case 4:
		turn = `
	 _______
	|/      |
	|      
	|			  
	|      
	|____________
	`
	case 5:
		turn = `
	 _______
	|/      
	|			  
	|      
	|____________
	`
	case 6:
		turn = `
	        
	|       
	|			  
	|      
	|____________
	`
	case 7:
		turn = `
	        
	        
	 			  
	       
	|____________
	`
	case 8:
		turn = `

` 
	}
	fmt.Println(turn)
}

func drawState(g *Game, letter string) {
	fmt.Print("Gessed : ")
	drawLetters(g.LettersGuessed)

	fmt.Print("Used : ")
	drawLetters(g.LettersUsed)

	switch g.State {
	case "goodGuess":
		fmt.Println("Good guess!")
	case "alreadyGuessed":
		fmt.Printf("You've already giessed '%s'", letter)
		fmt.Println()
	case "badGuess":
		fmt.Printf("Bad Guess, '%s' is not in the work", letter)
		fmt.Println()
	case "lost":
		fmt.Println("You've lost! :(") 
		fmt.Println("The word was:")
		drawLetters(g.Letters)
	case "won":
		fmt.Println("Congratulations, you've won! :)")
		drawLetters(g.Letters)
	}
}

func drawLetters(ls []string) {
	for _, l := range ls {
		fmt.Printf("%s", l)
	}
	fmt.Println()
}
