package main

import "fmt"

const MaxGridSizeX = 5
const MaxGridSizeY = 5

func turnRover(currentDir string, direction rune) string {
	if direction == 'L' {
		switch currentDir {
		case "N":
			return "W"
		case "W":
			return "S"
		case "S":
			return "E"
		case "E":
			return "N"
		}
	}
	switch currentDir {
	case "N":
		return "E"
	case "W":
		return "N"
	case "S":
		return "W"
	case "E":
		return "S"
	}
	return "E" // e stand for error
}

func moveRover(posX, posY int, dir string) (int, int) {
	nextMoveX := 0
	nextMoveY := 0
	switch dir {
	case "N":
		nextMoveX = posX
		nextMoveY = posY + 1
	case "W":
		nextMoveX = posX - 1
		nextMoveY = posY
	case "S":
		nextMoveX = posX
		nextMoveY = posY - 1
	case "E":
		nextMoveX = posX + 1
		nextMoveY = posY
	}

	if nextMoveX > MaxGridSizeX {
		nextMoveX = 0
	}

	if nextMoveY > MaxGridSizeY {
		nextMoveY = 0
	}

	return nextMoveX, nextMoveY
}

func validateCommands(commands string) error {
	for _, command := range commands {
		if command != 'M' && command != 'L' && command != 'R' {
			return fmt.Errorf("invalid command")
		}
	}
	return nil
}

func acceptPositions(commands string) (string, error) {
	err := validateCommands(commands)
	if err != nil {
		return "", fmt.Errorf("could not validate commands: %w", err)
	}
	currentPosX := 0
	currentPosY := 0
	direction := "N"
	for _, command := range commands {
		switch command {
		case 'L', 'R':
			direction = turnRover(direction, command)
		case 'M':
			currentPosX, currentPosY = moveRover(currentPosX, currentPosY, direction)
		}
	}
	return fmt.Sprintf("%d:%d:%s", currentPosX, currentPosY, direction), nil
}

func main() {
	position, err := acceptPositions("RMMLMN")
	if err != nil {
		fmt.Println("there was an error:", err)
		return
	}
	fmt.Println("position: ", position)
}
