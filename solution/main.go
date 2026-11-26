// Command figlet is a byte-for-byte Go port of pyfiglet's FIGlet renderer
// (pyfiglet @ 255827efbc09d662875dad50fa0edc1e1263bf45).
//
// Fonts (.flf) are embedded so the program works from any working directory.
package main

import (
	"embed"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

//go:embed fonts/*.flf
var fontsFS embed.FS

const (
	smEqual     = 1
	smLowline   = 2
	smHierarchy = 4
	smPair      = 8
	smBigX      = 16
	smHardblank = 32
	smKern      = 64
	smSmush     = 128
)

// ---------------------------------------------------------------- font -----

type font struct {
	height         int
	hardBlank      string
	hardRune       rune
	printDirection int // -1 when the header has no print-direction field
	smushMode      int
	chars          map[rune][][]rune
	width          map[rune]int
}

var wsClass = `[\s\x0B\x{85}\p{Zs}]`

func isPySpace(r rune) bool { return unicode.IsSpace(r) }

// pySplitLines mirrors str.splitlines() for the separators that matter here.
func pySplitLines(s string) []string {
	var out []string
	var cur []rune
	runes := []rune(s)
	flush := func() {
		out = append(out, string(cur))
		cur = cur[:0]
	}
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch r {
		case '\r':
			if i+1 < len(runes) && runes[i+1] == '\n' {
				i++
			}
			flush()
		case '\n', '\v', '\f', '\x1c', '\x1d', '\x1e', '\u0085', '\u2028', '\u2029':
			flush()
		default:
			cur = append(cur, r)
		}
	}
	if len(cur) > 0 || (len(runes) > 0 && !isLineBreak(runes[len(runes)-1])) {
		out = append(out, string(cur))
	}
	return out
}

func isLineBreak(r rune) bool {
	switch r {
	case '\r', '\n', '\v', '\f', '\x1c', '\x1d', '\x1e', '\u0085', '\u2028', '\u2029':
		return true
	}
	return false
}

func lastEndRune(line []rune) (rune, bool) {
	if len(line) == 0 {
		return 0, false
	}
	for i := len(line) - 1; i >= 0; i-- {
		if !isPySpace(line[i]) {
			return line[i], true
		}
	}
	return line[0], true
}

func loadFont(name string) (*font, error) {
	data, err := fontsFS.ReadFile("fonts/" + name + ".tlf")
	if err != nil {
		data, err = fontsFS.ReadFile("fonts/" + name + ".flf")
	}
	if err != nil {
		return nil, fmt.Errorf("requested font %q not found", name)
	}

	lines := pySplitLines(string(data))
	if len(lines) == 0 {
		return nil, fmt.Errorf("empty font")
	}
	header := []rune(lines[0])
	if len(header) < 5 || (header[0] != 't' && header[0] != 'f') ||
		header[1] != 'l' || header[2] != 'f' || header[3] != '2' {
		return nil, fmt.Errorf("%s is not a valid figlet font", name)
	}
	fields := strings.Fields(string(header[5:]))
	if len(fields) < 6 {
		return nil, fmt.Errorf("malformed header for %s", name)
	}

	f := &font{
		hardBlank:      fields[0],
		printDirection: -1,
		chars:          map[rune][][]rune{},
		width:          map[rune]int{},
	}
	height, err := strconv.Atoi(fields[1])
	if err != nil {
		return nil, err
	}
	oldLayout, err := strconv.Atoi(fields[4])
	if err != nil {
		return nil, err
	}
	commentLines, err := strconv.Atoi(fields[5])
	if err != nil {
		return nil, err
	}
	f.height = height
	fullLayout := -1
	if len(fields) > 6 {
		v, err := strconv.Atoi(fields[6])
		if err != nil {
			return nil, err
		}
		f.printDirection = v
	}
	if len(fields) > 7 {
		v, err := strconv.Atoi(fields[7])
		if err != nil {
			return nil, err
		}
		fullLayout = v
	}
	if fullLayout < 0 {
		if oldLayout == 0 {
			fullLayout = 64
		} else if oldLayout < 0 {
			fullLayout = 0
		} else {
			fullLayout = (oldLayout & 31) | 128
		}
	}
	f.smushMode = fullLayout
	if len(f.hardBlank) > 0 {
		f.hardRune = []rune(f.hardBlank)[0]
	}

	pos := 1 + commentLines
	if pos > len(lines) {
		return nil, fmt.Errorf("problem parsing %s font", name)
	}

	readChar := func() (int, [][]rune, error) {
		width := 0
		rows := make([][]rune, 0, height)
		var endRe *regexp.Regexp
		for r := 0; r < height; r++ {
			if pos >= len(lines) {
				return 0, nil, fmt.Errorf("problem parsing %s font: not enough lines", name)
			}
			line := []rune(lines[pos])
			pos++
			if endRe == nil {
				end, ok := lastEndRune(line)
				if !ok {
					return 0, nil, fmt.Errorf("problem parsing %s font", name)
				}
				endRe = regexp.MustCompile(regexp.QuoteMeta(string(end)) + `{1,2}` + wsClass + `*$`)
			}
			line = []rune(endRe.ReplaceAllString(string(line), ""))
			if len(line) > width {
				width = len(line)
			}
			rows = append(rows, line)
		}
		return width, rows, nil
	}

	for i := rune(32); i < 127; i++ {
		w, rows, err := readChar()
		if err != nil {
			return nil, err
		}
		if i == 32 || joinedNonEmpty(rows) {
			f.chars[i] = rows
			f.width[i] = w
		}
	}

	if pos < len(lines) {
		for _, r := range "ÄÖÜäöüß" {
			w, rows, err := readChar()
			if err != nil {
				return nil, err
			}
			if joinedNonEmpty(rows) {
				f.chars[r] = rows
				f.width[r] = w
			}
		}
	}

	for pos < len(lines) {
		line := strings.TrimSpace(lines[pos])
		pos++
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		token := fields[0]
		if !strings.HasPrefix(strings.ToLower(token), "0x") {
			continue
		}
		code, err := strconv.ParseInt(token[2:], 16, 64)
		if err != nil {
			continue
		}
		w, rows, err := readChar()
		if err != nil {
			return nil, err
		}
		if joinedNonEmpty(rows) {
			f.chars[rune(code)] = rows
			f.width[rune(code)] = w
		}
	}
	return f, nil
}

func joinedNonEmpty(rows [][]rune) bool {
	for _, row := range rows {
		if len(row) > 0 {
			return true
		}
	}
	return false
}

// ------------------------------------------------------------- builder -----

type buffer [][]rune

type blankMarker struct {
	rows     [][]rune
	iterator int
}

type builder struct {
	text      []rune
	direction string
	width     int
	font      *font
	justify   string

	iterator          int
	maxSmush          int
	curCharWidth      int
	prevCharWidth     int
	currentTotalWidth int

	blankMarkers []blankMarker
	product      []buffer
	buf          buffer
}

func newBuilder(text string, f *font, direction string, width int, justify string) *builder {
	b := &builder{
		text:      []rune(text),
		direction: direction,
		width:     width,
		font:      f,
		justify:   justify,
		buf:       make(buffer, f.height),
	}
	for i := range b.buf {
		b.buf[i] = []rune{}
	}
	return b
}

func (b *builder) isNotFinished() bool { return b.iterator < len(b.text) }

func (b *builder) getCharAt(i int) ([][]rune, bool) {
	if i < 0 || i >= len(b.text) {
		return nil, false
	}
	rows, ok := b.font.chars[b.text[i]]
	return rows, ok
}

func (b *builder) getCharWidthAt(i int) (int, bool) {
	if i < 0 || i >= len(b.text) {
		return 0, false
	}
	w, ok := b.font.width[b.text[i]]
	return w, ok
}

func (b *builder) snapshot() [][]rune {
	cp := make([][]rune, len(b.buf))
	copy(cp, b.buf)
	return cp
}

func (b *builder) addCharToProduct() {
	curChar, hasChar := b.getCharAt(b.iterator)

	if b.text[b.iterator] == '\n' {
		b.blankMarkers = append(b.blankMarkers, blankMarker{b.snapshot(), b.iterator})
		b.handleNewLine()
		return
	}
	if !hasChar {
		return
	}
	curWidth, _ := b.getCharWidthAt(b.iterator)
	if b.width < curWidth {
		fmt.Fprintf(os.Stderr, "Width is not enough to print this character\n")
		os.Exit(1)
	}
	b.curCharWidth = curWidth
	b.maxSmush = b.smushAmount(curChar)
	b.currentTotalWidth = len(b.buf[0]) + b.curCharWidth - b.maxSmush

	if b.text[b.iterator] == ' ' {
		b.blankMarkers = append(b.blankMarkers, blankMarker{b.snapshot(), b.iterator})
	}

	if b.currentTotalWidth >= b.width {
		b.handleNewLine()
	} else {
		for row := 0; row < b.font.height; row++ {
			b.addCurCharRowToBufferRow(curChar, row)
		}
	}
	b.prevCharWidth = b.curCharWidth
}

func (b *builder) goToNextChar() { b.iterator++ }

func (b *builder) returnProduct() string {
	if len(b.buf[0]) != 0 {
		b.product = append(b.product, b.buf)
	}
	return b.formatProduct()
}

func (b *builder) formatProduct() string {
	var sb strings.Builder
	for _, buf := range b.product {
		buf = b.justifyString(b.justify, buf)
		sb.WriteString(b.replaceHardblanks(buf))
	}
	return sb.String()
}

func (b *builder) justifyString(justify string, buf buffer) buffer {
	switch justify {
	case "right":
		for row := 0; row < b.font.height; row++ {
			n := b.width - len(buf[row]) - 1
			if n > 0 {
				buf[row] = append(repeatSpace(n), buf[row]...)
			}
		}
	case "center":
		for row := 0; row < b.font.height; row++ {
			n := (b.width - len(buf[row])) / 2
			if n > 0 {
				buf[row] = append(repeatSpace(n), buf[row]...)
			}
		}
	}
	return buf
}

func repeatSpace(n int) []rune {
	out := make([]rune, n)
	for i := range out {
		out[i] = ' '
	}
	return out
}

func (b *builder) replaceHardblanks(buf buffer) string {
	rows := make([]string, len(buf))
	for i, row := range buf {
		rows[i] = string(row)
	}
	s := strings.Join(rows, "\n") + "\n"
	return strings.ReplaceAll(s, b.font.hardBlank, " ")
}

func (b *builder) updateSmushedCharInLeftBuffer(addLeft []rune, idx int, smushed rune) []rune {
	if idx < 0 || idx > len(addLeft) {
		return addLeft
	}
	addLeft[idx] = smushed
	return addLeft
}

func (b *builder) smushRow(curChar [][]rune, row int) ([]rune, []rune) {
	addLeft := append([]rune(nil), b.buf[row]...)
	addRight := append([]rune(nil), curChar[row]...)

	if b.direction == "right-to-left" {
		addLeft, addRight = addRight, addLeft
	}

	for i := 0; i < b.maxSmush; i++ {
		idx := len(addLeft) - b.maxSmush + i
		if idx < 0 || idx >= len(addLeft) {
			continue
		}
		if i >= len(addRight) {
			continue
		}
		left := addLeft[idx]
		right := addRight[i]
		smushed, ok := b.smushChars(left, right)
		if ok {
			addLeft = b.updateSmushedCharInLeftBuffer(addLeft, idx, smushed)
		}
	}
	return addLeft, addRight
}

func (b *builder) addCurCharRowToBufferRow(curChar [][]rune, row int) {
	addLeft, addRight := b.smushRow(curChar, row)
	rest := addRight
	if b.maxSmush > 0 && b.maxSmush <= len(addRight) {
		rest = addRight[b.maxSmush:]
	} else if b.maxSmush > len(addRight) {
		rest = nil
	}
	out := make([]rune, 0, len(addLeft)+len(rest))
	out = append(out, addLeft...)
	out = append(out, rest...)
	b.buf[row] = out
}

func (b *builder) cutBufferCommon() {
	b.currentTotalWidth = 0
	b.buf = make(buffer, b.font.height)
	for i := range b.buf {
		b.buf[i] = []rune{}
	}
	b.blankMarkers = nil
	b.prevCharWidth = 0
	curChar, ok := b.getCharAt(b.iterator)
	if !ok {
		return
	}
	b.maxSmush = b.smushAmount(curChar)
}

func (b *builder) cutBufferAtLastBlank(savedBuffer [][]rune, savedIterator int) {
	b.product = append(b.product, savedBuffer)
	b.iterator = savedIterator
	b.cutBufferCommon()
}

func (b *builder) cutBufferAtLastChar() {
	b.product = append(b.product, b.buf)
	b.iterator--
	b.cutBufferCommon()
}

func (b *builder) getLastBlank() ([][]rune, int) {
	if len(b.blankMarkers) == 0 {
		return nil, -1
	}
	m := b.blankMarkers[len(b.blankMarkers)-1]
	b.blankMarkers = b.blankMarkers[:len(b.blankMarkers)-1]
	return m.rows, m.iterator
}

func (b *builder) handleNewLine() {
	savedBuffer, savedIterator := b.getLastBlank()
	if savedIterator != -1 {
		b.cutBufferAtLastBlank(savedBuffer, savedIterator)
	} else {
		b.cutBufferAtLastChar()
	}
}

func (b *builder) smushAmount(curChar [][]rune) int {
	if b.font.smushMode&(smSmush|smKern) == 0 {
		return 0
	}
	maxSmush := b.curCharWidth
	for row := 0; row < b.font.height; row++ {
		lineLeft := b.buf[row]
		lineRight := curChar[row]
		if b.direction == "right-to-left" {
			lineLeft, lineRight = lineRight, lineLeft
		}

		linebd := len(lineLeft) - 1
		for linebd >= 0 && lineLeft[linebd] == ' ' {
			linebd--
		}
		if linebd < 0 {
			linebd = 0
		}
		var ch1 rune
		ch1ok := false
		if linebd < len(lineLeft) {
			ch1 = lineLeft[linebd]
			ch1ok = true
		} else {
			linebd = 0
		}

		charbd := 0
		for charbd < len(lineRight) && lineRight[charbd] == ' ' {
			charbd++
		}
		var ch2 rune
		ch2ok := false
		if charbd < len(lineRight) {
			ch2 = lineRight[charbd]
			ch2ok = true
		} else {
			charbd = len(lineRight)
		}

		amt := charbd + len(lineLeft) - 1 - linebd
		if !ch1ok || ch1 == ' ' {
			amt++
		} else if ch2ok {
			if _, ok := b.smushChars(ch1, ch2); ok {
				amt++
			}
		}
		if amt < maxSmush {
			maxSmush = amt
		}
	}
	return maxSmush
}

func containsRune(set string, r rune) bool { return strings.ContainsRune(set, r) }

// smushChars returns (result, true) where pyfiglet returns a character, and
// (0, false) where pyfiglet returns None.
func (b *builder) smushChars(left, right rune) (rune, bool) {
	if left == ' ' {
		return right, true
	}
	if right == ' ' {
		return left, true
	}
	if b.prevCharWidth < 2 || b.curCharWidth < 2 {
		return 0, false
	}
	if b.font.smushMode&smSmush == 0 {
		return 0, false
	}
	if b.font.smushMode&63 == 0 {
		if left == b.font.hardRune {
			return right, true
		}
		if right == b.font.hardRune {
			return left, true
		}
		if b.direction == "right-to-left" {
			return left, true
		}
		return right, true
	}
	if b.font.smushMode&smHardblank != 0 {
		if left == b.font.hardRune && right == b.font.hardRune {
			return left, true
		}
	}
	if left == b.font.hardRune || right == b.font.hardRune {
		return 0, false
	}
	if b.font.smushMode&smEqual != 0 {
		if left == right {
			return left, true
		}
	}

	type pair struct{ a, b string }
	var smushes []pair
	if b.font.smushMode&smLowline != 0 {
		smushes = append(smushes, pair{"_", `|/\\[]{}()<>`})
	}
	if b.font.smushMode&smHierarchy != 0 {
		smushes = append(smushes,
			pair{"|", `/\\[]{}()<>`},
			pair{`\\/`, `[]{}()<>`},
			pair{"[]", `{}()<>`},
			pair{"{}", `()<>`},
			pair{"()", "<>"},
		)
	}
	for _, p := range smushes {
		if containsRune(p.a, left) && containsRune(p.b, right) {
			return right, true
		}
		if containsRune(p.a, right) && containsRune(p.b, left) {
			return left, true
		}
	}

	if b.font.smushMode&smPair != 0 {
		for _, p := range [][2]rune{{left, right}, {right, left}} {
			if (p[0] == '[' && p[1] == ']') || (p[0] == '{' && p[1] == '}') || (p[0] == '(' && p[1] == ')') {
				return '|', true
			}
		}
	}

	if b.font.smushMode&smBigX != 0 {
		if left == '/' && right == '\\' {
			return '|', true
		}
		if right == '/' && left == '\\' {
			return 'Y', true
		}
		if left == '>' && right == '<' {
			return 'X', true
		}
	}
	return 0, false
}

// ------------------------------------------------------------ figlet -------

func render(text string, f *font, direction, justify string, width int) string {
	b := newBuilder(text, f, direction, width, justify)
	for b.isNotFinished() {
		b.addCharToProduct()
		b.goToNextChar()
	}
	return b.returnProduct()
}

func resolveDirection(f *font, requested string) string {
	if requested != "auto" {
		return requested
	}
	if f.printDirection == 1 {
		return "right-to-left"
	}
	return "left-to-right"
}

func resolveJustify(direction, requested string) string {
	if requested != "auto" {
		return requested
	}
	if direction == "right-to-left" {
		return "right"
	}
	return "left"
}

// ------------------------------------------------------- post-process ------

func newFromList(rows []string) string {
	return strings.Join(rows, "\n") + "\n"
}

func translateRow(row string, table *[256]rune) string {
	runes := []rune(row)
	for i, r := range runes {
		if r < 256 {
			runes[i] = table[r]
		}
	}
	return string(runes)
}

func reverseString(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func reverseFiglet(s string) string {
	rows := pySplitLines(s)
	for i, row := range rows {
		rows[i] = reverseString(translateRow(row, &reverseMap))
	}
	return newFromList(rows)
}

func flipFiglet(s string) string {
	rows := pySplitLines(s)
	out := make([]string, 0, len(rows))
	for i := len(rows) - 1; i >= 0; i-- {
		out = append(out, translateRow(rows[i], &flipMap))
	}
	return newFromList(out)
}

func stripSurroundingNewlines(s string) string {
	var out []string
	seen := false
	for _, row := range pySplitLines(s) {
		if strings.TrimSpace(row) != "" || seen {
			seen = true
			out = append(out, row)
		}
	}
	return strings.TrimRightFunc(newFromList(out), unicode.IsSpace)
}

func normalizeSurroundingNewlines(s string) string {
	return "\n" + stripSurroundingNewlines(s) + "\n"
}

// --------------------------------------------------------------- main ------

type options struct {
	font      string
	direction string
	justify   string
	width     int
	reverse   bool
	flip      bool
	strip     bool
	normalize bool
}

func usage() {
	fmt.Fprintln(os.Stderr, "Usage: figlet [options] [text..]")
}

func parseArgs(args []string) (options, []string, error) {
	o := options{font: "standard", direction: "auto", justify: "auto", width: 80}
	var text []string

	takeValue := func(i *int, inline string) (string, error) {
		if inline != "" {
			return inline, nil
		}
		if *i+1 >= len(args) {
			return "", fmt.Errorf("option requires a value")
		}
		*i = *i + 1
		return args[*i], nil
	}

	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			text = append(text, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "--") {
			name := a[2:]
			inline := ""
			if k := strings.IndexByte(name, '='); k >= 0 {
				inline = name[k+1:]
				name = name[:k]
			}
			switch name {
			case "font":
				v, err := takeValue(&i, inline)
				if err != nil {
					return o, nil, err
				}
				o.font = v
			case "direction":
				v, err := takeValue(&i, inline)
				if err != nil {
					return o, nil, err
				}
				o.direction = v
			case "justify":
				v, err := takeValue(&i, inline)
				if err != nil {
					return o, nil, err
				}
				o.justify = v
			case "width":
				v, err := takeValue(&i, inline)
				if err != nil {
					return o, nil, err
				}
				n, err := strconv.Atoi(v)
				if err != nil {
					return o, nil, err
				}
				o.width = n
			case "reverse":
				o.reverse = true
			case "flip":
				o.flip = true
			case "strip-surrounding-newlines":
				o.strip = true
			case "normalize-surrounding-newlines":
				o.normalize = true
			default:
				return o, nil, fmt.Errorf("no such option: --%s", name)
			}
			continue
		}
		if len(a) > 1 && a[0] == '-' {
			switch a {
			case "-f":
				v, err := takeValue(&i, "")
				if err != nil {
					return o, nil, err
				}
				o.font = v
			case "-D":
				v, err := takeValue(&i, "")
				if err != nil {
					return o, nil, err
				}
				o.direction = v
			case "-j":
				v, err := takeValue(&i, "")
				if err != nil {
					return o, nil, err
				}
				o.justify = v
			case "-w":
				v, err := takeValue(&i, "")
				if err != nil {
					return o, nil, err
				}
				n, err := strconv.Atoi(v)
				if err != nil {
					return o, nil, err
				}
				o.width = n
			case "-r":
				o.reverse = true
			case "-F":
				o.flip = true
			case "-s":
				o.strip = true
			case "-n":
				o.normalize = true
			default:
				return o, nil, fmt.Errorf("no such option: %s", a)
			}
			continue
		}
		text = append(text, a)
	}
	return o, text, nil
}

func main() {
	o, text, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "figlet: %s\n", err)
		os.Exit(2)
	}
	if len(text) == 0 {
		usage()
		os.Exit(1)
	}
	f, err := loadFont(o.font)
	if err != nil {
		fmt.Printf("pyfiglet error: requested font %q not found.\n", o.font)
		os.Exit(1)
	}
	direction := resolveDirection(f, o.direction)
	justify := resolveJustify(direction, o.justify)

	out := render(strings.Join(text, " "), f, direction, justify, o.width)
	if o.reverse {
		out = reverseFiglet(out)
	}
	if o.flip {
		out = flipFiglet(out)
	}
	if o.strip {
		out = stripSurroundingNewlines(out)
	} else if o.normalize {
		out = normalizeSurroundingNewlines(out)
	}

	w := os.Stdout
	w.WriteString(out)
	w.WriteString("\n")
}
