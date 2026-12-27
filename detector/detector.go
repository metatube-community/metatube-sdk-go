package detector

import (
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/disintegration/imaging"
	"github.com/xjasonlyu/yunet"

	"github.com/metatube-community/metatube-sdk-go/common/cluster"
	"github.com/metatube-community/metatube-sdk-go/detector/internal/geomath"
	"github.com/metatube-community/metatube-sdk-go/detector/internal/position"
)

const (
	// maxImageSize limits the width and height of the image to detect.
	maxImageSize = 650

	// minFaceScore filters out likely false positives.
	minFaceScore = 0.5
	// confidentFaceScore is the score at which no more angles are needed.
	confidentFaceScore = 0.8
)

// DetectFaces returns the faces in img, or nil if the detection fails.
func DetectFaces(d *yunet.Detector, img image.Image) []yunet.Face {
	faces, err := d.Detect(img)
	if err != nil {
		return nil
	}
	return slices.DeleteFunc(faces, func(face yunet.Face) bool {
		return face.Score < minFaceScore
	})
}

// DetectFacesWithRotation detects faces in the rotated img and maps them back.
// The angle must be a multiple of 90 degrees.
func DetectFacesWithRotation(d *yunet.Detector, img image.Image, rotatedAngle float64) []yunet.Face {
	if rotatedAngle == 0 {
		return DetectFaces(d, img)
	}
	var (
		rotatedImg = imaging.Rotate(img, rotatedAngle, color.Transparent)
		invAngle   = math.Mod(360-rotatedAngle, 360)
	)
	rotateBack := func(x, y int) image.Point {
		x, y = geomath.RotatePoint(
			x, y,
			rotatedImg.Bounds().Dx(),
			rotatedImg.Bounds().Dy(),
			invAngle,
		)
		return image.Pt(x, y).Add(img.Bounds().Min)
	}
	faces := DetectFaces(d, rotatedImg)
	for i := range faces {
		face := &faces[i]
		face.Rect = image.Rectangle{
			Min: rotateBack(face.Rect.Min.X, face.Rect.Min.Y),
			Max: rotateBack(face.Rect.Max.X, face.Rect.Max.Y),
		}.Canon()
		for _, p := range []*image.Point{
			&face.Landmarks.RightEye,
			&face.Landmarks.LeftEye,
			&face.Landmarks.NoseTip,
			&face.Landmarks.RightMouthCorner,
			&face.Landmarks.LeftMouthCorner,
		} {
			*p = rotateBack(p.X, p.Y)
		}
	}
	return faces
}

// DetectFacesWithMultiAngles detects faces in img at different angles, one by
// one, until it finds a confident face.
func DetectFacesWithMultiAngles(d *yunet.Detector, img image.Image) []yunet.Face {
	var faces []yunet.Face
	for _, angle := range []float64{0, 90, 270} {
		found := DetectFacesWithRotation(d, img, angle)
		faces = append(faces, found...)
		// faces are in descending order of score.
		if len(found) > 0 && found[0].Score >= confidentFaceScore {
			break
		}
	}
	return faces
}

func FindPrimaryFaceAxisRatio(img image.Image, ratio float64, advanced bool, debugs ...debugFunc) (float64, bool) {
	d, err := yunet.New()
	if err != nil {
		return 0, false
	}
	defer d.Close()
	// limit max size for performance and memory usage.
	img = imaging.Fit(
		img, maxImageSize, maxImageSize,
		imaging.NearestNeighbor, /* fastest */
	)
	detectFunc := func(img image.Image) []yunet.Face {
		if !advanced {
			// simple face detection.
			return DetectFaces(d, img)
		}
		// detect faces from different angles.
		return DetectFacesWithMultiAngles(d, img)
	}
	faces := detectFunc(img)
	// compute axis based on the ratio.
	axis := dominantAxisByRatio(img, ratio)
	// compute pos-vector groups based on distances.
	groups := clusterFaceVectors(img, faces, axis)
	// callback debug functions.
	defer func() {
		for _, fn := range debugs {
			fn(img, faces, groups)
		}
	}()
	vec, ok := getDominantVector(groups)
	if !ok || vec.Dim() != 1 /* only one dimension vector expected due to Select(dim) */ {
		return 0, false
	}
	return float64(vec.At(0)), true
}

// debugFunc should be used for debugging only.
type debugFunc func(image.Image, []yunet.Face, []cluster.Group[position.WeightedVector, float64])
