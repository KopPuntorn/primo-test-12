package main

func Merge(collection_1 []int, collection_2 []int, collection_3 []int) []int {
	n1, n2, n3 := len(collection_1), len(collection_2), len(collection_3)
	result := make([]int, 0, n1+n2+n3)
	i, j, k := n1-1, 0, 0

	for len(result) < n1+n2+n3 {
		minVal := 0
		chosenSource := -1

		if i >= 0 {
			minVal = collection_1[i]
			chosenSource = 1
		}

		if j < n2 {
			if chosenSource == -1 || collection_2[j] < minVal {
				minVal = collection_2[j]
				chosenSource = 2
			}
		}

		if k < n3 {
			if chosenSource == -1 || collection_3[k] < minVal {
				minVal = collection_3[k]
				chosenSource = 3
			}
		}

		switch chosenSource {
		case 1:
			result = append(result, collection_1[i])
			i--
		case 2:
			result = append(result, collection_2[j])
			j++
		case 3:
			result = append(result, collection_3[k])
			k++
		}
	}

	return result
}
