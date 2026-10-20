package player

import (
	"bufio"
	"fmt"
	"strings"
)

func GetInput(r *bufio.Reader, message string) ([]string, error) {
	fmt.Print(message)
	input, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}

	return strings.Fields(input), nil
}