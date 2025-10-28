# Tic-Tac-Toe Game in Go

A simple command-line Tic-Tac-Toe game written in Go that allows two players to play against each other.

## Features

- Two-player gameplay (Player 1: X, Player 2: O)
- Interactive command-line interface
- Win detection for all possible winning combinations
- Draw detection when the board is full
- Input validation and error handling
- Clean board display with position indicators

## How to Play

1. The game displays a 3x3 grid with positions numbered 1-9:
   ```
      |   |   
    1 | 2 | 3 
   ___|___|___
      |   |   
    4 | 5 | 6 
   ___|___|___
      |   |   
    7 | 8 | 9 
      |   |   
   ```

2. Players take turns entering a number (1-9) to place their mark
3. Player 1 uses "X" and Player 2 uses "O"
4. The first player to get three marks in a row (horizontally, vertically, or diagonally) wins
5. If all positions are filled without a winner, the game ends in a draw

## Installation and Running

### Prerequisites
- Go 1.21 or higher installed on your system

### Clone and Run
```bash
# Clone the repository
git clone <repository-url>
cd TicTacToeGo

# Run the game
go run cmd/main.go
```

### Build Executable
```bash
# Build the game
go build -o tictactoe cmd/main.go

# Run the executable
./tictactoe
```

## Contributing

Feel free to fork this project and submit pull requests for improvements such as:
- AI opponent
- Different board sizes
- Score tracking
- Better UI/graphics
- Network multiplayer

## License

This project is open source and available under the MIT License.