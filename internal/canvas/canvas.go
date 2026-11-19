package canvas

import (
	"errors"
	"image"
	"image/color"
	"slices"
	"sync"
	"uuid"
)

type Canvas struct {
	width  int
	height int

	current uuid.UUID
	points  map[uuid.UUID][]pixel
	mu      sync.RWMutex
}

func New(width, height int) *Canvas {
	if width <= 0 || height <= 0 {
		panic("height and width must be positive")
	}

	c := Canvas{
		current: uuid.NewV7(),
		points:  make(map[uuid.UUID][]pixel),
		width:   width,
		height:  height,
	}

	pixels := make([]pixel, width*height)
	c.points[c.current] = pixels

	for i := range len(pixels) {
		pixels[i] = pixel{R: 0xFF, G: 0xFF, B: 0xFF}
	}

	return &c
}

var (
	ErrPointNotFound = errors.New("point not found")
	ErrBadDimensions = errors.New("dimensions do not match")
)

type pixel struct {
	R, G, B uint8
}

func (c *Canvas) Dims() (width, height int) {
	return c.width, c.height
}

func (c *Canvas) Current() uuid.UUID {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.current
}

func (c *Canvas) Paint(parentId uuid.UUID, image image.Image) (uuid.UUID, error) {
	rect := image.Bounds()
	if rect.Dx() != c.width || rect.Dy() != c.height {
		return uuid.UUID{}, ErrBadDimensions
	}

	c.mu.RLock()
	parent, in := c.points[parentId]
	current := c.points[c.current]
	c.mu.RUnlock()
	if !in {
		return uuid.UUID{}, ErrPointNotFound
	}

	w, h := c.width, c.height
	current = slices.Clone(current)

	var i int
	for x := range w {
		for y := range h {
			s := parent[i]
			t := color.RGBAModel.Convert(image.At(x, y)).(color.RGBA)

			r, g, b, a := overlayDiff(s, pixel{R: t.R, G: t.G, B: t.B})
			current[i].R = (255-a)*current[i].R + r
			current[i].G = (255-a)*current[i].G + g
			current[i].B = (255-a)*current[i].B + b
			i++
		}
	}

	id := uuid.NewV7()

	c.mu.Lock()
	c.points[id] = current
	if id.Compare(c.current) > 0 {
		c.current = id
	}
	c.mu.Unlock()

	return id, nil
}

func (c *Canvas) See(uuid uuid.UUID) (image.Image, error) {
	c.mu.RLock()
	pixels, in := c.points[uuid]
	c.mu.RUnlock()
	if !in {
		return nil, ErrPointNotFound
	}

	w, h := c.width, c.height
	image := image.NewRGBA(image.Rect(0, 0, w, h))

	var i int
	for x := range w {
		for y := range h {
			image.SetRGBA(x, y, color.RGBA{
				R: pixels[i].R,
				G: pixels[i].G,
				B: pixels[i].B,
				A: 0xFF,
			})
			i++
		}
	}

	return image, nil
}

func overlayDiff(bc, fc pixel) (R, G, B, A uint8) {
	b := [3]float64{
		float64(bc.R) / 255,
		float64(bc.G) / 255,
		float64(bc.B) / 255,
	}
	f := [3]float64{
		float64(fc.R) / 255,
		float64(fc.G) / 255,
		float64(fc.B) / 255,
	}

	var alpha float64
	for i := range 3 {
		if f[i] > b[i] && b[i] < 1 {
			alpha = max(alpha, (f[i]-b[i])/(1-b[i]))
		} else if f[i] < b[i] && b[i] > 0 {
			alpha = max(alpha, (b[i]-f[i])/b[i])
		}
	}
	alpha = min(1, alpha)

	if alpha == 0 {
		return 0, 0, 0, 0
	}

	R = uint8(min(255, max(0, b[0]+(f[0]-b[0])/alpha)))
	G = uint8(min(255, max(0, b[1]+(f[1]-b[1])/alpha)))
	B = uint8(min(255, max(0, b[2]+(f[2]-b[2])/alpha)))
	A = uint8(alpha * 255)
	return
}
