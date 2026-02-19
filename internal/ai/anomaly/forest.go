package anomaly

import (
	"math"
	"math/rand"
)

// IsolationForest implements the Isolation Forest algorithm for anomaly detection.
type IsolationForest struct {
	trees       []*iTree
	numTrees    int
	sampleSize  int
	numFeatures int
}

type iTree struct {
	root *iNode
}

type iNode struct {
	left     *iNode
	right    *iNode
	feature  int     // split feature index
	split    float64 // split value
	size     int     // number of samples at this node (for external nodes)
	isLeaf   bool
}

// NewIsolationForest creates a new forest with the given parameters.
func NewIsolationForest(numTrees, sampleSize int) *IsolationForest {
	return &IsolationForest{
		numTrees:   numTrees,
		sampleSize: sampleSize,
	}
}

// Fit trains the forest on the given data.
// data is a 2D slice: data[sample_index][feature_index].
func (f *IsolationForest) Fit(data [][]float64) {
	if len(data) == 0 {
		return
	}
	f.numFeatures = len(data[0])
	maxDepth := int(math.Ceil(math.Log2(float64(f.sampleSize))))

	f.trees = make([]*iTree, f.numTrees)
	for i := 0; i < f.numTrees; i++ {
		sample := subsample(data, f.sampleSize)
		f.trees[i] = &iTree{
			root: buildTree(sample, 0, maxDepth, f.numFeatures),
		}
	}
}

// Score returns the anomaly score for a single data point.
// Score close to 1 means anomaly, close to 0 means normal.
func (f *IsolationForest) Score(point []float64) float64 {
	if len(f.trees) == 0 {
		return 0
	}

	var totalPathLength float64
	for _, tree := range f.trees {
		totalPathLength += pathLength(point, tree.root, 0)
	}
	avgPath := totalPathLength / float64(len(f.trees))

	// Normalize using the average path length of unsuccessful search in BST
	c := averagePathLength(float64(f.sampleSize))
	if c == 0 {
		return 0
	}

	return math.Pow(2, -avgPath/c)
}

// ScoreBatch scores multiple points and returns their anomaly scores.
func (f *IsolationForest) ScoreBatch(data [][]float64) []float64 {
	scores := make([]float64, len(data))
	for i, point := range data {
		scores[i] = f.Score(point)
	}
	return scores
}

func buildTree(data [][]float64, depth, maxDepth, numFeatures int) *iNode {
	if len(data) <= 1 || depth >= maxDepth {
		return &iNode{
			isLeaf: true,
			size:   len(data),
		}
	}

	// Pick random feature
	feature := rand.Intn(numFeatures)

	// Find min/max for this feature
	minVal, maxVal := data[0][feature], data[0][feature]
	for _, row := range data[1:] {
		if row[feature] < minVal {
			minVal = row[feature]
		}
		if row[feature] > maxVal {
			maxVal = row[feature]
		}
	}

	// If all values are the same, create leaf
	if minVal == maxVal {
		return &iNode{
			isLeaf: true,
			size:   len(data),
		}
	}

	// Random split point between min and max
	split := minVal + rand.Float64()*(maxVal-minVal)

	var left, right [][]float64
	for _, row := range data {
		if row[feature] < split {
			left = append(left, row)
		} else {
			right = append(right, row)
		}
	}

	return &iNode{
		feature: feature,
		split:   split,
		left:    buildTree(left, depth+1, maxDepth, numFeatures),
		right:   buildTree(right, depth+1, maxDepth, numFeatures),
	}
}

func pathLength(point []float64, node *iNode, currentDepth float64) float64 {
	if node.isLeaf {
		return currentDepth + averagePathLength(float64(node.size))
	}

	if point[node.feature] < node.split {
		return pathLength(point, node.left, currentDepth+1)
	}
	return pathLength(point, node.right, currentDepth+1)
}

// averagePathLength computes c(n), the average path length of unsuccessful search in BST.
func averagePathLength(n float64) float64 {
	if n <= 1 {
		return 0
	}
	if n == 2 {
		return 1
	}
	// Euler-Mascheroni constant ≈ 0.5772
	return 2*(math.Log(n-1)+0.5772156649) - 2*(n-1)/n
}

func subsample(data [][]float64, size int) [][]float64 {
	if len(data) <= size {
		return data
	}
	perm := rand.Perm(len(data))
	sample := make([][]float64, size)
	for i := 0; i < size; i++ {
		sample[i] = data[perm[i]]
	}
	return sample
}
