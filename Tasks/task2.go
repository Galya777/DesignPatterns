package Tasks

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

/* ============================================================
   STEP 1: Label hierarchy
   ============================================================ */

type Label interface {
	GetText() string
}

// SimpleLabel implements Label
type SimpleLabel struct {
	value string
}

func NewSimpleLabel(value string) *SimpleLabel {
	return &SimpleLabel{value}
}

func (l *SimpleLabel) GetText() string {
	return l.value
}

// RichLabel implements Label with extra style data
type RichLabel struct {
	value string
	color string
	font  string
	size  int
}

func NewRichLabel(value, color, font string, size int) *RichLabel {
	return &RichLabel{value, color, font, size}
}

func (l *RichLabel) GetText() string {
	return fmt.Sprintf("[%s %dpt %s] %s", l.color, l.size, l.font, l.value)
}

/* ============================================================
   STEP 2: Text transformations (Strategy)
   ============================================================ */

type TextTransformation interface {
	Transform(text string) string
}

// CapitalizeTransformation capitalizes the first letter
type CapitalizeTransformation struct{}

func (CapitalizeTransformation) Transform(text string) string {
	if len(text) == 0 {
		return text
	}
	runes := []rune(text)
	runes[0] = []rune(strings.ToUpper(string(runes[0])))[0]
	return string(runes)
}

type LeftTrimTransformation struct{}

func (LeftTrimTransformation) Transform(text string) string {
	return strings.TrimLeft(text, " \t\n\r")
}

type RightTrimTransformation struct{}

func (RightTrimTransformation) Transform(text string) string {
	return strings.TrimRight(text, " \t\n\r")
}

type NormalizeSpaceTransformation struct{}

func (NormalizeSpaceTransformation) Transform(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

type DecorateTransformation struct{}

func (DecorateTransformation) Transform(text string) string {
	return fmt.Sprintf("-={ %s }=-", text)
}

type CensorTransformation struct {
	word string
}

func NewCensorTransformation(word string) *CensorTransformation {
	return &CensorTransformation{word}
}

func (t *CensorTransformation) Transform(text string) string {
	if t.word == "" {
		return text
	}
	return strings.ReplaceAll(text, t.word, strings.Repeat("*", len(t.word)))
}

type ReplaceTransformation struct {
	old, new string
}

func NewReplaceTransformation(a, b string) *ReplaceTransformation {
	return &ReplaceTransformation{a, b}
}

func (t *ReplaceTransformation) Transform(text string) string {
	return strings.ReplaceAll(text, t.old, t.new)
}

/* ============================================================
   STEP 3: Decorators (classic GoF)
   ============================================================ */

type LabelDecoratorBase struct {
	subject Label
}

func (d *LabelDecoratorBase) GetText() string {
	if d.subject == nil {
		return ""
	}
	return d.subject.GetText()
}

/* --- TextTransformationDecorator --- */
type TextTransformationDecorator struct {
	LabelDecoratorBase
	transformation TextTransformation
}

func NewTextTransformationDecorator(label Label, t TextTransformation) *TextTransformationDecorator {
	return &TextTransformationDecorator{LabelDecoratorBase{label}, t}
}

func (d *TextTransformationDecorator) GetText() string {
	orig := d.subject.GetText()
	return d.transformation.Transform(orig)
}

/* --- RandomTransformationDecorator --- */
type RandomTransformationDecorator struct {
	LabelDecoratorBase
	transformations []TextTransformation
}

func NewRandomTransformationDecorator(label Label, ts []TextTransformation) *RandomTransformationDecorator {
	rand.Seed(time.Now().UnixNano())
	return &RandomTransformationDecorator{LabelDecoratorBase{label}, ts}
}

func (d *RandomTransformationDecorator) GetText() string {
	if len(d.transformations) == 0 {
		return d.subject.GetText()
	}
	t := d.transformations[rand.Intn(len(d.transformations))]
	return t.Transform(d.subject.GetText())
}

/* --- CyclingTransformationsDecorator --- */
type CyclingTransformationsDecorator struct {
	LabelDecoratorBase
	transformations []TextTransformation
	current         int
}

func NewCyclingTransformationsDecorator(label Label, ts []TextTransformation) *CyclingTransformationsDecorator {
	return &CyclingTransformationsDecorator{LabelDecoratorBase{label}, ts, 0}
}

func (d *CyclingTransformationsDecorator) GetText() string {
	if len(d.transformations) == 0 {
		return d.subject.GetText()
	}
	t := d.transformations[d.current]
	d.current = (d.current + 1) % len(d.transformations)
	return t.Transform(d.subject.GetText())
}

/* ============================================================
   STEP 4: Removing decorators dynamically
   ============================================================ */

func RemoveDecoratorFrom(label Label, toRemove LabelDecoratorBase) Label {
	if ld, ok := label.(interface {
		remove(LabelDecoratorBase) Label
	}); ok {
		return ld.remove(toRemove)
	}
	return label
}

func (d *LabelDecoratorBase) remove(toRemove LabelDecoratorBase) Label {
	if d == nil || d.subject == nil {
		return d
	}
	// compare types
	if fmt.Sprintf("%T", d) == fmt.Sprintf("%T", &toRemove) {
		return d.subject
	}
	if subj, ok := d.subject.(*LabelDecoratorBase); ok {
		d.subject = subj.remove(toRemove)
	}
	return d
}

/* ============================================================
   STEP 5: CompositeTransformation
   ============================================================ */

type CompositeTransformation struct {
	transformations []TextTransformation
}

func NewCompositeTransformation(ts ...TextTransformation) *CompositeTransformation {
	return &CompositeTransformation{ts}
}

func (c *CompositeTransformation) Transform(text string) string {
	result := text
	for _, t := range c.transformations {
		result = t.Transform(result)
	}
	return result
}

/* ============================================================
   DEMO / TEST
   ============================================================ */

func main() {
	fmt.Println("=== Label Decoration Demo ===")
	lbl := NewSimpleLabel("   some   abc text   ")

	// Build transformations
	tCap := CapitalizeTransformation{}
	tTrimL := LeftTrimTransformation{}
	tTrimR := RightTrimTransformation{}
	tNorm := NormalizeSpaceTransformation{}
	tDec := DecorateTransformation{}
	tReplace := NewReplaceTransformation("text", "word")

	// Composite: Trim + Normalize + Capitalize + Replace + Decorate
	composite := NewCompositeTransformation(tTrimL, tTrimR, tNorm, tCap, tReplace, tDec)

	// Wrap label with composite decorator
	deco := NewTextTransformationDecorator(lbl, composite)

	fmt.Println("Original:", lbl.GetText())
	fmt.Println("Decorated:", deco.GetText())

	// Random example
	randomDeco := NewRandomTransformationDecorator(lbl,
		[]TextTransformation{tCap, tDec, tNorm})
	fmt.Println("Random1:", randomDeco.GetText())
	fmt.Println("Random2:", randomDeco.GetText())

	// Cycling example
	cycle := NewCyclingTransformationsDecorator(lbl,
		[]TextTransformation{tTrimL, tNorm, tDec})
	fmt.Println("Cycle1:", cycle.GetText())
	fmt.Println("Cycle2:", cycle.GetText())
	fmt.Println("Cycle3:", cycle.GetText())
	fmt.Println("Cycle4 (loops):", cycle.GetText())
}
