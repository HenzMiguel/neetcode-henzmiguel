import ("slices")

func minEatingSpeed(piles []int, h int) int {
	r := slices.Max(piles)		
	l := 1

	res := r
	for l <= r {
		mid := l + (r - l) / 2
		time := 0
		
		for _, pile := range piles {
			time += int(math.Ceil(float64(pile) / float64(mid)))
		}

		if time <= h {
			res = mid
			r = mid - 1
		}else {
			l = mid + 1
		}
	}

	return res
}
