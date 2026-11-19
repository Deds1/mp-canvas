package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"io"
	"net/http"
	"time"
	"uuid"

	"github.com/alan-b-lima/mp-canvas/internal/canvas"
	"github.com/alan-b-lima/mp-canvas/pkg/sse"
)

func main() {
	var mux http.ServeMux
	c := canvasHandler{Canvas: canvas.New(2, 2)}

	mux.Handle("GET /", http.FileServer(http.Dir("./external")))
	mux.HandleFunc("GET /canvas/{uuid}/", c.Get)
	mux.HandleFunc("GET /canvas/watch/", c.Watch)
	mux.HandleFunc("POST /canvas/{parent}/", c.Post)

	if err := http.ListenAndServe(":8080", &mux); err != nil {
		fmt.Println(err)
		return
	}
}

type canvasHandler struct {
	Canvas *canvas.Canvas
}

func (c *canvasHandler) Get(w http.ResponseWriter, r *http.Request) {
	var id uuid.UUID
	switch uuidstr := r.PathValue("uuid"); uuidstr {
	case "current":
		id = c.Canvas.Current()

	default:
		var err error
		id, err = uuid.Parse(uuidstr)
		if err != nil {
			http.Error(w, "400 bad request", http.StatusBadRequest)
			return
		}
	}

	image, err := c.Canvas.See(id)
	if err != nil {
		http.Error(w, "404 not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/octec-stream")
	w.WriteHeader(http.StatusOK)

	if err := writeCanvas(w, id, image); err != nil {
		http.Error(w, "500 internal server error", http.StatusInternalServerError)
		return
	}
}

func (c *canvasHandler) Watch(w http.ResponseWriter, r *http.Request) {
	// Isso é código de exemplo, você deve modificada-lo.

	sse, err := sse.NewSink(w, r)
	if err != nil {
		http.Error(w, "500 internal server error", http.StatusInternalServerError)
		return
	}

	for {
		select {
		case <-time.After(time.Second):
			fmt.Fprintf(sse, "Hello, World at %s", time.Now().Format(time.DateTime))
			sse.Dispatch()

		case <-r.Context().Done():
			return
		}
	}
}

func (c *canvasHandler) Post(w http.ResponseWriter, r *http.Request) {
	// Isso é código de exemplo, você deve modificada-lo.

	uuid, err := uuid.Parse(r.PathValue("parent"))
	if err != nil {
		http.Error(w, "400 bad request", http.StatusBadRequest)
		return
	}

	if r.Header.Get("Content-Type") != "application/octec-stream" {
		http.Error(w, "415 unsupported media type", http.StatusUnsupportedMediaType)
		return
	}

	buf, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "507 insufficient storage", http.StatusInsufficientStorage)
	}

	width, height := c.Canvas.Dims()
	image := image.NewRGBA(image.Rect(0, 0, width, height))

	var i int
	for x := range width {
		for y := range height {
			image.Set(x, y, color.RGBA{
				R: buf[i+0],
				G: buf[i+1],
				B: buf[i+2],
				A: buf[i+3],
			})
			i += 4
		}
	}

	uuid, err = c.Canvas.Paint(uuid, image)
	switch err {
	case canvas.ErrBadDimensions:
		http.Error(w, "400 bad request", http.StatusBadRequest)
		return

	case canvas.ErrPointNotFound:
		http.Error(w, "404 not found", http.StatusNotFound)
		return

	default:
		http.Error(w, "500 internal server error", http.StatusInternalServerError)
		return

	case nil:
		w.Header().Add("Content-Type", "text/plain")
		w.WriteHeader(http.StatusCreated)

		io.WriteString(w, uuid.String())
	}
}

func writeCanvas(w io.Writer, uuid uuid.UUID, image image.Image) error {
	rect := image.Bounds()
	width, height := rect.Dx(), rect.Dy()

	buf := make([]byte, 0, 36+4+4+width*height*4)
	buf, _ = uuid.AppendText(buf)

	buf = binary.LittleEndian.AppendUint32(buf, uint32(width))
	buf = binary.LittleEndian.AppendUint32(buf, uint32(height))

	for x := range width {
		for y := range height {
			c := color.RGBAModel.Convert(image.At(x, y)).(color.RGBA)

			buf = append(buf, c.R)
			buf = append(buf, c.G)
			buf = append(buf, c.B)
			buf = append(buf, c.A)
		}
	}

	_, err := w.Write(buf)
	return err
}
