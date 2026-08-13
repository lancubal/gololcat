package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
)

func rgb(i int) (int, int, int) {
	var f = 0.1
	return int(math.Sin(f*float64(i)+0)*127 + 128),
		int(math.Sin(f*float64(i)+2*math.Pi/3)*127 + 128),
		int(math.Sin(f*float64(i)+4*math.Pi/3)*127 + 128)
}

func printRainbow(reader io.Reader) {
	bufReader := bufio.NewReader(reader)
	j := 0

	for {
		input, err := bufReader.ReadString('\n')

		for i := 0; i < len(input); i++ {
			r, g, b := rgb(j)
			fmt.Printf("\033[38;2;%d;%d;%dm%c\033[0m", r, g, b, input[i])
			j++
		}

		if err == io.EOF {
			break
		}
	}
}

func main() {
	printRainbow(os.Stdin)
}
