package sub

// Move only measured local entries. Leave external, unknown and explicitly
// placed groups alone. Avoid churn on small differences by requiring a
// ten-point improvement over every measured entry a candidate passes.
func rankedOrder(tags []string, scores map[string]int) []int {
	order := make([]int, len(tags))
	var positions []int
	for i, tag := range tags {
		order[i] = i
		if _, ok := scores[tag]; ok && tag != "" {
			positions = append(positions, i)
		}
	}
	for i := 1; i < len(positions); i++ {
		for j := i; j > 0; j-- {
			a, b := positions[j-1], positions[j]
			if scores[tags[order[b]]]-scores[tags[order[a]]] < 10 {
				break
			}
			order[a], order[b] = order[b], order[a]
		}
	}
	return order
}
func reorder[T any](items []T, order []int) []T {
	result := make([]T, len(items))
	for i, j := range order {
		result[i] = items[j]
	}
	return result
}
