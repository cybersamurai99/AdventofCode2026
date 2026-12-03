package main

import (
	"fmt"
	"os"
)

var waypointPosition = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func travelDistance(program []byte) (int64, error) {
	const cycleLength = 6

	position := 0 // red
	var total int64

	for _, instruction := range program {
		target, ok := waypointPosition[instruction]
		if !ok {
			return 0, fmt.Errorf("invalid waypoint instruction %q", instruction)
		}

		distance := (target - position + cycleLength) % cycleLength
		if distance == 0 {
			distance = cycleLength
		}

		total += int64(distance)
		position = target
	}

	return total, nil
}

func rearrangedTravelDistance(program []byte) (int64, error) {
	const cycleLength = 6

	counts := make(map[byte]int)
	for _, instruction := range program {
		if _, ok := waypointPosition[instruction]; !ok {
			return 0, fmt.Errorf("invalid waypoint instruction %q", instruction)
		}
		counts[instruction]++
	}

	position := 0 // red
	var total int64

	for remaining := len(program); remaining > 0; remaining-- {
		bestInstruction := byte(0)
		bestDistance := -1

		for instruction, target := range waypointPosition {
			if counts[instruction] == 0 {
				continue
			}

			distance := (target - position + cycleLength) % cycleLength
			if distance == 0 {
				distance = cycleLength
			}

			if distance > bestDistance {
				bestDistance = distance
				bestInstruction = instruction
			}
		}

		if bestInstruction == 0 {
			return 0, fmt.Errorf("could not rearrange program")
		}

		counts[bestInstruction]--
		total += int64(bestDistance)
		position = waypointPosition[bestInstruction]
	}

	return total, nil
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	distance, err := rearrangedTravelDistance(input)
	if err != nil {
		panic(err)
	}

	fmt.Println(distance)
}
