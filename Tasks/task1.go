package Tasks

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

/*
Interfaces and figures
*/

// Figure is the abstract base that all figures implement.
type Figure interface {
	Perimeter() float64
	Clone() Figure
	String() string
}

/* --- Triangle --- */
type Triangle struct {
	A, B, C float64
}

func (t *Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

func (t *Triangle) Clone() Figure {
	// deep copy (primitive fields)
	return &Triangle{A: t.A, B: t.B, C: t.C}
}

func (t *Triangle) String() string {
	return fmt.Sprintf("triangle %s %s %s",
		formatFloat(t.A), formatFloat(t.B), formatFloat(t.C))
}

/* --- Circle --- */
type Circle struct {
	R float64
}

func (c *Circle) Perimeter() float64 {
	// circumference
	return 2 * math.Pi * c.R
}

func (c *Circle) Clone() Figure {
	return &Circle{R: c.R}
}

func (c *Circle) String() string {
	return fmt.Sprintf("circle %s", formatFloat(c.R))
}

/* --- Rectangle --- */
type Rectangle struct {
	W, H float64
}

func (r *Rectangle) Perimeter() float64 {
	return 2 * (r.W + r.H)
}

func (r *Rectangle) Clone() Figure {
	return &Rectangle{W: r.W, H: r.H}
}

func (r *Rectangle) String() string {
	return fmt.Sprintf("rectangle %s %s", formatFloat(r.W), formatFloat(r.H))
}

/* helper to format floats compactly */
func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

/*
Factory patterns
*/

// FigureFactory is the per-input-method factory that returns Figure on Create.
type FigureFactory interface {
	Create() (Figure, error)
}

// -- Concrete factory: Parse a string into a figure (used by other factories) --
func ParseFigureFromString(line string) (Figure, error) {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil, errors.New("empty line")
	}
	parts := strings.Fields(line)
	switch strings.ToLower(parts[0]) {
	case "triangle":
		if len(parts) != 4 {
			return nil, errors.New("triangle requires 3 sides")
		}
		a, err := strconv.ParseFloat(parts[1], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid triangle side: %v", err)
		}
		b, err := strconv.ParseFloat(parts[2], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid triangle side: %v", err)
		}
		c, err := strconv.ParseFloat(parts[3], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid triangle side: %v", err)
		}
		if !validTriangle(a, b, c) {
			return nil, errors.New("triangle sides violate triangle inequality or non-positive sides")
		}
		return &Triangle{A: a, B: b, C: c}, nil

	case "circle":
		if len(parts) != 2 {
			return nil, errors.New("circle requires 1 parameter (radius)")
		}
		r, err := strconv.ParseFloat(parts[1], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid radius: %v", err)
		}
		if r <= 0 {
			return nil, errors.New("radius must be positive")
		}
		return &Circle{R: r}, nil

	case "rectangle":
		if len(parts) != 3 {
			return nil, errors.New("rectangle requires 2 sides")
		}
		w, err := strconv.ParseFloat(parts[1], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid rectangle side: %v", err)
		}
		h, err := strconv.ParseFloat(parts[2], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid rectangle side: %v", err)
		}
		if w <= 0 || h <= 0 {
			return nil, errors.New("rectangle sides must be positive")
		}
		return &Rectangle{W: w, H: h}, nil

	default:
		return nil, fmt.Errorf("unknown figure type: %s", parts[0])
	}
}

func validTriangle(a, b, c float64) bool {
	if a <= 0 || b <= 0 || c <= 0 {
		return false
	}
	return a+b > c && a+c > b && b+c > a
}

/* -- StreamFigureFactory reads lines from an io.Reader and uses ParseFigureFromString -- */
type StreamFigureFactory struct {
	scanner *bufio.Scanner
}

func NewStreamFigureFactory(r io.Reader) *StreamFigureFactory {
	sc := bufio.NewScanner(r)
	return &StreamFigureFactory{scanner: sc}
}

func (s *StreamFigureFactory) Create() (Figure, error) {
	for s.scanner.Scan() {
		line := s.scanner.Text()
		// skip empty lines until a non-empty is found (or EOF)
		if strings.TrimSpace(line) == "" {
			continue
		}
		return ParseFigureFromString(line)
	}
	if err := s.scanner.Err(); err != nil {
		return nil, err
	}
	return nil, io.EOF
}

/* -- RandomFigureFactory generates random valid figures -- */
type RandomFigureFactory struct {
	r *rand.Rand
}

func NewRandomFigureFactory(seed int64) *RandomFigureFactory {
	src := rand.NewSource(seed)
	return &RandomFigureFactory{r: rand.New(src)}
}

func (rf *RandomFigureFactory) Create() (Figure, error) {
	// pick a random type
	t := rf.r.Intn(3)
	switch t {
	case 0: // triangle - generate valid triangle
		// generate two sides and a small third so triangle inequality holds randomly
		// simpler: generate three positive numbers and if they don't form triangle, fix them
		a := rf.r.Float64()*9 + 1 // 1..10
		b := rf.r.Float64()*9 + 1 // 1..10
		maxC := a + b - 0.0001    // must be < a+b
		// ensure positive
		if maxC <= 0 {
			maxC = 1
		}
		c := rf.r.Float64()*(maxC-0.1) + 0.1 // small positive up to maxC
		if c <= 0 {
			c = 0.1
		}
		// shuffle sides
		sides := []float64{a, b, c}
		rf.r.Shuffle(len(sides), func(i, j int) { sides[i], sides[j] = sides[j], sides[i] })
		return &Triangle{A: sides[0], B: sides[1], C: sides[2]}, nil

	case 1: // circle
		r := rf.r.Float64()*9 + 0.1 // 0.1 .. 9.1
		return &Circle{R: r}, nil

	default: // rectangle
		w := rf.r.Float64()*9 + 0.1
		h := rf.r.Float64()*9 + 0.1
		return &Rectangle{W: w, H: h}, nil
	}
}

/* --- Abstract factory for selecting which FigureFactory to use based on input method --- */

type InputFactory struct{}

func (InputFactory) CreateFactory(method string, reader io.Reader) (FigureFactory, error) {
	switch strings.ToLower(method) {
	case "random":
		// reader ignored for random; seed using time
		return NewRandomFigureFactory(time.Now().UnixNano()), nil
	case "stdin":
		// use reader (should be os.Stdin)
		if reader == nil {
			return nil, errors.New("stdin factory requires a reader")
		}
		return NewStreamFigureFactory(reader), nil
	case "file":
		if reader == nil {
			return nil, errors.New("file factory requires a reader")
		}
		return NewStreamFigureFactory(reader), nil
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

/*
CLI and helpers
*/

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Figure Manager (triangle, circle, rectangle)")
	fmt.Println("Choose input method: Random | STDIN | File")
	fmt.Print("> ")
	methodLine, _ := reader.ReadString('\n')
	method := strings.TrimSpace(strings.ToLower(methodLine))

	af := InputFactory{}

	var factory FigureFactory
	var err error
	switch method {
	case "random":
		factory, err = af.CreateFactory("random", nil)
		if err != nil {
			fmt.Println("error creating factory:", err)
			return
		}
		fmt.Print("How many random figures to generate? ")
		n, err := readInt(reader)
		if err != nil {
			fmt.Println("invalid count:", err)
			return
		}
		figs, err := readNFromFactory(factory, n)
		if err != nil {
			fmt.Println("error generating figures:", err)
			return
		}
		interactiveLoop(reader, &figList{figs: figs})

	case "stdin":
		// ask for count and then read that many lines manually from STDIN as stream factory
		fmt.Print("How many figures will you enter? ")
		n, err := readInt(reader)
		if err != nil {
			fmt.Println("invalid count:", err)
			return
		}
		fmt.Printf("Enter %d figures, one per line (e.g. \"triangle 3 4 5\"):\n", n)
		// create a scanner that reads exactly next n lines from os.Stdin
		streamFactory := NewStreamFigureFactory(os.Stdin)
		figs, err := readNFromFactory(streamFactory, n)
		if err != nil {
			fmt.Println("error reading figures:", err)
			return
		}
		interactiveLoop(reader, &figList{figs: figs})

	case "file":
		fmt.Print("Enter filename: ")
		fnLine, _ := reader.ReadString('\n')
		filename := strings.TrimSpace(fnLine)
		f, err := os.Open(filename)
		if err != nil {
			fmt.Println("error opening file:", err)
			return
		}
		defer f.Close()
		factory, err = af.CreateFactory("file", f)
		if err != nil {
			fmt.Println("error creating file factory:", err)
			return
		}
		// ask how many figures to read (or read all)
		fmt.Print("How many figures to read? (enter 0 to read all) ")
		n, err := readInt(reader)
		if err != nil {
			fmt.Println("invalid count:", err)
			return
		}
		if n == 0 {
			// read until EOF
			figs := []Figure{}
			for {
				g, err := factory.Create()
				if err != nil {
					if err == io.EOF {
						break
					}
					fmt.Println("error reading figure:", err)
					return
				}
				figs = append(figs, g)
			}
			interactiveLoop(reader, &figList{figs: figs})
		} else {
			figs, err := readNFromFactory(factory, n)
			if err != nil {
				fmt.Println("error reading figures:", err)
				return
			}
			interactiveLoop(reader, &figList{figs: figs})
		}

	default:
		fmt.Println("Unknown input method. Please run again and choose Random, STDIN, or File.")
	}
}

/* convenience: read N figures using a factory */
func readNFromFactory(factory FigureFactory, n int) ([]Figure, error) {
	res := make([]Figure, 0, n)
	for i := 0; i < n; i++ {
		f, err := factory.Create()
		if err != nil {
			return nil, fmt.Errorf("creating figure %d: %w", i+1, err)
		}
		res = append(res, f)
	}
	return res, nil
}

/* CLI interactive operations */

type figList struct {
	figs []Figure
}

func interactiveLoop(reader *bufio.Reader, fl *figList) {
	for {
		fmt.Println()
		fmt.Println("Operations: list | delete <index> | duplicate <index> | save <filename> | exit")
		fmt.Print("> ")
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		switch parts[0] {
		case "list":
			fl.list()
		case "delete":
			if len(parts) != 2 {
				fmt.Println("delete requires an index: delete 2")
				continue
			}
			idx, err := strconv.Atoi(parts[1])
			if err != nil || idx < 1 || idx > len(fl.figs) {
				fmt.Println("invalid index")
				continue
			}
			fl.delete(idx - 1)
		case "duplicate":
			if len(parts) != 2 {
				fmt.Println("duplicate requires an index: duplicate 2")
				continue
			}
			idx, err := strconv.Atoi(parts[1])
			if err != nil || idx < 1 || idx > len(fl.figs) {
				fmt.Println("invalid index")
				continue
			}
			fl.duplicate(idx - 1)
		case "save":
			if len(parts) != 2 {
				fmt.Println("save requires a filename: save out.txt")
				continue
			}
			if err := fl.saveToFile(parts[1]); err != nil {
				fmt.Println("error saving file:", err)
			} else {
				fmt.Println("saved.")
			}
		case "exit":
			fmt.Println("bye")
			return
		default:
			fmt.Println("unknown command")
		}
	}
}

func (f *figList) list() {
	if len(f.figs) == 0 {
		fmt.Println("(no figures)")
		return
	}
	for i, fig := range f.figs {
		fmt.Printf("%d) %s  | perimeter = %s\n", i+1, fig.String(), formatFloat(fig.Perimeter()))
	}
}

func (f *figList) delete(i int) {
	if i < 0 || i >= len(f.figs) {
		fmt.Println("index out of range")
		return
	}
	f.figs = append(f.figs[:i], f.figs[i+1:]...)
	fmt.Println("deleted.")
}

func (f *figList) duplicate(i int) {
	if i < 0 || i >= len(f.figs) {
		fmt.Println("index out of range")
		return
	}
	clone := f.figs[i].Clone()
	// insert clone after original
	news := make([]Figure, 0, len(f.figs)+1)
	news = append(news, f.figs[:i+1]...)
	news = append(news, clone)
	if i+1 < len(f.figs) {
		news = append(news, f.figs[i+1:]...)
	}
	f.figs = news
	fmt.Println("duplicated.")
}

func (f *figList) saveToFile(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	w := bufio.NewWriter(file)
	for _, fig := range f.figs {
		_, err := w.WriteString(fig.String() + "\n")
		if err != nil {
			return err
		}
	}
	return w.Flush()
}

/* small helpers */

func readInt(r *bufio.Reader) (int, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return 0, err
	}
	line = strings.TrimSpace(line)
	i, err := strconv.Atoi(line)
	if err != nil {
		return 0, err
	}
	if i < 0 {
		return 0, errors.New("must be non-negative")
	}
	return i, nil
}
