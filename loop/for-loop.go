package loop

func RunLoop() int {
	sum := 0
	for sum < 10 {
		sum += 1
	}
	return sum
}
