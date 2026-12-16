package detector

import (
	"image"
	"math"

	"github.com/xjasonlyu/facedetection"

	"github.com/metatube-community/metatube-sdk-go/common/cluster"
	"github.com/metatube-community/metatube-sdk-go/detector/internal/position"
)

const (
	// tolerance defines the max distance between
	// two vectors to be considered as the same.
	tolerance = 0.05
)

func filterFacesByScore(faces []facedetection.Face, score float64) []facedetection.Face {
	var filtered []facedetection.Face
	for _, face := range faces {
		if face.Score >= score {
			filtered = append(filtered, face)
		}
	}
	return filtered
}

func computeFaceWeight(face facedetection.Face) float64 {
	// face size * score^6, so that size decides between confident faces
	// and unlikely ones are only a fallback.
	return math.Sqrt(float64(face.Rect.Dx()*face.Rect.Dy())) * math.Pow(face.Score, 6)
}

func extractFaceVector(img image.Image, face facedetection.Face) position.Vector {
	var (
		bounds = img.Bounds()
		center = face.Rect.Min.Add(face.Rect.Max).Div(2).Sub(bounds.Min)
	)
	return position.NewVector(
		position.Position(float64(center.X)/float64(bounds.Dx())), // X
		position.Position(float64(center.Y)/float64(bounds.Dy())), // Y
	)
}

func dominantAxisByRatio(img image.Image, ratio float64) int {
	var (
		width  = img.Bounds().Dx()
		height = img.Bounds().Dy()
	)
	if int(float64(height)*ratio) < width {
		return 0 // X
	} else {
		return 1 // Y
	}
}

func clusterFaceVectors(img image.Image, faces []facedetection.Face, dims ...int) []cluster.Group[position.WeightedVector, float64] {
	vecs := make([]position.WeightedVector, len(faces))
	for i, face := range faces {
		vec := extractFaceVector(img, face)
		vecs[i] = position.NewWeightedVector(
			// select vector dimensions:
			// X:(0), Y:(1), XY:(0,1).
			vec.Select(dims...),
			computeFaceWeight(face),
		)
	}
	return cluster.GroupByDistance(vecs, tolerance)
}

func getDominantVector(groups []cluster.Group[position.WeightedVector, float64]) (position.Vector, bool) {
	if len(groups) == 0 {
		return position.Vector{}, false
	}
	// sort weighted vector groups.
	cluster.SortGroupsByWeight(groups)
	// calculate the average vector.
	vec := position.WeightedAverageVector(groups[0].Items)
	return vec, true
}
