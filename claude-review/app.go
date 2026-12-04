package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type Mode int

const (
	ModeNormal Mode = iota
	ModeVisual
	ModeInsert
	ModeConfirm
	ModeHelp
	ModeSearch
)

type Focus int

const (
	FocusFiles Focus = iota
	FocusDiff
)

const (
	editorHeight       = 5
	popupSnippet       = 8
	stackBelowWidth    = 100
	wheelStep          = 3
	doubleClickTimeout = 400 * time.Millisecond
	helpColumn         = 50
	sideStep           = 8
	gutterWidth        = 14
	noRow              = -1
)

type helpEntry struct {
	keys        string
	description string
}

type helpSection struct {
	name    string
	entries []helpEntry
}

var helpSections = []helpSection{
	{"Files list", []helpEntry{
		{"j k ↓ ↑", "next / previous file"},
		{"gg G", "first / last file"},
		{"l Enter Tab", "go to the diff"},
		{"]f [f", "next / previous file"},
		{"/", "search all files"},
	}},
	{"Diff", []helpEntry{
		{"j k ↓ ↑", "next / previous line"},
		{"Ctrl-d Ctrl-u", "half page down / up"},
		{"Ctrl-f Ctrl-b", "page down / up"},
		{"gg G", "first / last line"},
		{"} {", "next / previous hunk"},
		{"]f [f", "next / previous file"},
		{"]c [c", "next / previous comment"},
		{"zl zh", "scroll right / left"},
		{"zL zH", "scroll half a screen"},
		{"h Tab", "go to the files list"},
	}},
	{"Search", []helpEntry{
		{"/", "search all files (Go regexp)"},
		{"Enter Esc", "jump / cancel"},
		{"↑ ↓", "search history"},
		{"n N", "next / previous match"},
		{"Esc", "hide the matches"},
	}},
	{"Comments", []helpEntry{
		{"v V", "select a range of lines"},
		{"Esc", "cancel the selection"},
		{"c", "comment, or edit the comment here"},
		{"dd", "delete the comment here"},
		{"u", "undo the last delete"},
		{"C", "general comment"},
		{"Esc (popup)", "save the comment"},
		{"Ctrl-C (popup)", "discard (twice if changed)"},
	}},
	{"Mouse", []helpEntry{
		{"click", "select a file or line"},
		{"drag", "select a range of lines"},
		{"Shift-click", "extend the selection"},
		{"double-click", "comment on the line"},
		{"wheel", "scroll, sideways too"},
	}},
	{"Review", []helpEntry{
		{"S", "send all comments to Claude"},
		{"b", "uncommitted / whole branch"},
		{"q Ctrl-C", "quit, keeping draft comments"},
		{"?", "show this help"},
	}},
}

type displayLine struct {
	comment bool
	row     int
	text    string
}

type App struct {
	files       []DiffFile
	bases       []Base
	baseIndex   int
	baseNote    string
	load        func(ref string) ([]DiffFile, error)
	drafts      Drafts
	comments    []*Comment
	send        func(string) error
	highlighter *Highlighter
	now         func() time.Time

	mode           Mode
	modeBeforeHelp Mode
	focus          Focus
	fileIndex      int
	filesScroll    int
	diffScroll     int
	cursor         int
	anchor         int
	pending        string
	status         string
	sent           int
	width          int
	height         int
	helpScroll     int
	hscroll        int

	lastDeleted      *Comment
	lastDeletedIndex int

	editor       textarea.Model
	editing      *Comment
	editingRows  []Row
	editingText  string
	discardArmed bool

	dragFrom      int
	lastClickRow  int
	lastClickTime time.Time

	output  string
	hovered bool

	searchFrom    searchView
	searchInput   string
	inputRe       *regexp.Regexp
	lastPattern   string
	lastRe        *regexp.Regexp
	highlight     bool
	searchHistory []string
	historyIndex  int
}

type AppOptions struct {
	Bases       []Base
	Start       int
	BaseNote    string
	Load        func(ref string) ([]DiffFile, error)
	Status      string
	Output      string
	Drafts      Drafts
	Send        func(string) error
	Highlighter *Highlighter
	Now         func() time.Time
}

func NewApp(options AppOptions) (*App, error) {
	comments, err := options.Drafts.Load()
	if err != nil {
		return nil, err
	}
	now := options.Now
	if now == nil {
		now = time.Now
	}
	app := &App{
		bases:        options.Bases,
		baseIndex:    options.Start,
		baseNote:     options.BaseNote,
		load:         options.Load,
		status:       options.Status,
		output:       options.Output,
		drafts:       options.Drafts,
		comments:     comments,
		send:         options.Send,
		highlighter:  options.Highlighter,
		now:          now,
		anchor:       noRow,
		dragFrom:     noRow,
		lastClickRow: noRow,
		width:        80,
		height:       24,
	}
	files, err := app.load(app.base().Ref)
	if err != nil {
		return nil, err
	}
	app.files = files
	app.selectFile(0, true)
	return app, nil
}

func (a *App) base() Base {
	return a.bases[a.baseIndex]
}

func (a *App) switchBase() {
	if len(a.bases) < 2 {
		a.status = "No other base: " + a.baseNote
		return
	}
	next := (a.baseIndex + 1) % len(a.bases)
	files, err := a.load(a.bases[next].Ref)
	if err != nil {
		a.status = "Switching base failed: " + err.Error()
		return
	}
	path := ""
	if file := a.currentFile(); file != nil {
		path = file.Path
	}
	a.baseIndex = next
	a.files = files
	if a.highlighter != nil {
		a.highlighter.Reset()
	}
	a.fileIndex = 0
	for i, file := range files {
		if file.Path == path {
			a.fileIndex = i
		}
	}
	a.filesScroll = 0
	a.selectFile(a.fileIndex, true)
	if a.currentFile() == nil {
		a.focus = FocusFiles
	}
	a.status = "Changes against " + a.base().Label
}

func (a *App) Init() tea.Cmd {
	return nil
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		if a.mode == ModeInsert {
			a.editor.SetWidth(a.popupInner())
		}
		return a, nil
	case tea.KeyPressMsg:
		return a, a.handleKey(msg)
	case tea.MouseMsg:
		a.handleMouse(msg)
		return a, nil
	case tea.PasteMsg:
		if a.mode == ModeSearch {
			a.pasteSearch(msg.Content)
			return a, nil
		}
	}
	return a, a.forwardToEditor(msg)
}

func (a *App) View() tea.View {
	view := tea.NewView(a.Render())
	view.AltScreen = true
	view.MouseMode = tea.MouseModeAllMotion
	return view
}

func (a *App) currentFile() *DiffFile {
	if a.fileIndex < 0 || a.fileIndex >= len(a.files) {
		return nil
	}
	return &a.files[a.fileIndex]
}

func (a *App) rows() []Row {
	if file := a.currentFile(); file != nil {
		return file.Rows
	}
	return nil
}

func (a *App) Selection() (int, int) {
	start := a.cursor
	if a.anchor != noRow {
		start = a.anchor
	}
	return min(start, a.cursor), max(start, a.cursor)
}

func (a *App) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if a.mode != ModeConfirm {
		a.status = ""
	}
	switch a.mode {
	case ModeInsert:
		return a.insertKey(key, msg)
	case ModeConfirm:
		return a.confirmKey(key)
	case ModeHelp:
		a.helpKey(key)
		return nil
	case ModeSearch:
		a.searchKey(key, msg)
		return nil
	}
	return a.normalKey(key)
}

func (a *App) normalKey(key string) tea.Cmd {
	if a.pending != "" {
		sequence := a.pending + key
		a.pending = ""
		switch sequence {
		case "gg":
			a.edge(true)
			return nil
		case "dd":
			a.deleteComment()
			return nil
		case "zl":
			a.scrollSideways(sideStep)
			return nil
		case "zh":
			a.scrollSideways(-sideStep)
			return nil
		case "zL":
			a.scrollSideways(a.codeWidth() / 2)
			return nil
		case "zH":
			a.scrollSideways(-a.codeWidth() / 2)
			return nil
		case "]f":
			a.selectFile(a.fileIndex+1, false)
			return nil
		case "[f":
			a.selectFile(a.fileIndex-1, false)
			return nil
		case "]c":
			a.jumpComment(1)
			return nil
		case "[c":
			a.jumpComment(-1)
			return nil
		}
	}
	switch key {
	case "q", "ctrl+c":
		a.saveDrafts()
		return tea.Quit
	case "esc":
		a.anchor = noRow
		a.mode = ModeNormal
		a.highlight = false
	case "tab":
		if a.focus == FocusFiles {
			a.focus = FocusDiff
		} else {
			a.focus = FocusFiles
		}
	case "h", "left":
		a.focus = FocusFiles
	case "l", "right", "enter":
		if a.currentFile() != nil {
			a.focus = FocusDiff
		}
	case "j", "down":
		a.move(1)
	case "k", "up":
		a.move(-1)
	case "ctrl+d":
		a.move(a.halfPage())
	case "ctrl+u":
		a.move(-a.halfPage())
	case "ctrl+f", "pgdown":
		a.move(a.diffRows())
	case "ctrl+b", "pgup":
		a.move(-a.diffRows())
	case "G":
		a.edge(false)
	case "g", "d", "z", "]", "[":
		a.pending = key
	case "u":
		a.undoDelete()
	case "}":
		a.jumpHunk(1)
	case "{":
		a.jumpHunk(-1)
	case "/":
		a.startSearch()
	case "n":
		a.repeatSearch(true)
	case "N":
		a.repeatSearch(false)
	case "v", "V":
		a.toggleVisual()
	case "c":
		return a.startComment()
	case "C":
		return a.startGeneralComment()
	case "S":
		a.askSubmit()
	case "b":
		a.switchBase()
	case "?":
		a.modeBeforeHelp = a.mode
		a.mode = ModeHelp
		a.helpScroll = 0
	}
	return nil
}

func (a *App) move(delta int) {
	if a.focus == FocusFiles {
		a.moveFile(delta)
	} else {
		a.moveCursor(delta)
	}
}

func (a *App) moveFile(delta int) {
	a.selectFile(clamp(a.fileIndex+delta, 0, max(len(a.files)-1, 0)), false)
}

func (a *App) moveCursor(delta int) {
	step := 1
	if delta < 0 {
		step = -1
	}
	for range abs(delta) {
		target := a.nextSelectable(a.cursor, step)
		if target == noRow {
			return
		}
		a.cursor = target
	}
}

func (a *App) edge(first bool) {
	if a.focus == FocusFiles {
		if first {
			a.selectFile(0, false)
		} else {
			a.selectFile(len(a.files)-1, false)
		}
		return
	}
	indices := a.selectableIndices()
	if len(indices) == 0 {
		a.cursor = 0
		return
	}
	if first {
		a.cursor = indices[0]
	} else {
		a.cursor = indices[len(indices)-1]
	}
}

func (a *App) selectableIndices() []int {
	var indices []int
	for i, row := range a.rows() {
		if row.Selectable() {
			indices = append(indices, i)
		}
	}
	return indices
}

func (a *App) nextSelectable(from, step int) int {
	rows := a.rows()
	for i := from + step; i >= 0 && i < len(rows); i += step {
		if rows[i].Selectable() {
			return i
		}
	}
	return noRow
}

func (a *App) selectFile(index int, force bool) {
	index = clamp(index, 0, max(len(a.files)-1, 0))
	if (index == a.fileIndex || len(a.files) == 0) && !force {
		return
	}
	a.fileIndex = index
	a.cursor = 0
	if indices := a.selectableIndices(); len(indices) > 0 {
		a.cursor = indices[0]
	}
	a.anchor = noRow
	a.diffScroll = 0
	a.hscroll = 0
	if a.mode == ModeVisual {
		a.mode = ModeNormal
	}
}

func (a *App) jumpHunk(direction int) {
	if a.focus != FocusDiff {
		return
	}
	var starts []int
	for i, row := range a.rows() {
		if row.Kind == RowHunk {
			if start := a.nextSelectable(i, 1); start != noRow {
				starts = append(starts, start)
			}
		}
	}
	if direction > 0 {
		for _, start := range starts {
			if start > a.cursor {
				a.cursor = start
				return
			}
		}
		return
	}
	for i := len(starts) - 1; i >= 0; i-- {
		if starts[i] < a.cursor {
			a.cursor = starts[i]
			return
		}
	}
}

func (a *App) jumpComment(direction int) {
	type place struct{ file, row int }
	var places []place
	for _, comment := range a.comments {
		if comment.General() {
			continue
		}
		for fi := range a.files {
			if a.files[fi].Path != comment.Path {
				continue
			}
			if row := rowIndex(&a.files[fi], comment.To, a.sameBase(comment)); row != noRow {
				places = append(places, place{fi, row})
			}
		}
	}
	if len(places) == 0 {
		a.status = "No comments"
		return
	}
	less := func(p, q place) bool { return p.file < q.file || (p.file == q.file && p.row < q.row) }
	for i := 1; i < len(places); i++ {
		for j := i; j > 0 && less(places[j], places[j-1]); j-- {
			places[j], places[j-1] = places[j-1], places[j]
		}
	}
	here := place{a.fileIndex, a.cursor}
	target := places[0]
	if direction > 0 {
		for _, p := range places {
			if less(here, p) {
				target = p
				break
			}
		}
	} else {
		target = places[len(places)-1]
		for i := len(places) - 1; i >= 0; i-- {
			if less(places[i], here) {
				target = places[i]
				break
			}
		}
	}
	a.selectFile(target.file, false)
	a.focus = FocusDiff
	a.cursor = target.row
}

func (a *App) toggleVisual() {
	if a.focus != FocusDiff || len(a.rows()) == 0 {
		return
	}
	if a.mode == ModeVisual {
		a.mode = ModeNormal
		a.anchor = noRow
		return
	}
	a.mode = ModeVisual
	a.anchor = a.cursor
}

func rowIndex(file *DiffFile, key Key, sameBase bool) int {
	for i, row := range file.Rows {
		if !row.Selectable() {
			continue
		}
		if key.New() > 0 && row.New == key.New() {
			return i
		}
		if key.New() == 0 && sameBase && row.New == 0 && row.Old == key.Old() {
			return i
		}
	}
	return noRow
}

func (a *App) commentRange(file *DiffFile, comment *Comment) (int, int) {
	same := a.sameBase(comment)
	first, last := rowIndex(file, comment.From, same), rowIndex(file, comment.To, same)
	if first == noRow || first > last {
		first = last
	}
	return first, last
}

func (a *App) sameBase(comment *Comment) bool {
	return comment.Base == "" || comment.Base == a.base().Ref
}

func (a *App) commentAt(index int) *Comment {
	file := a.currentFile()
	if file == nil {
		return nil
	}
	for _, comment := range a.comments {
		if comment.Path != file.Path {
			continue
		}
		first, last := a.commentRange(file, comment)
		if last != noRow && index >= first && index <= last {
			return comment
		}
	}
	return nil
}

func (a *App) selectedRows(first, last int) []Row {
	var picked []Row
	rows := a.rows()
	for i := first; i <= last && i < len(rows); i++ {
		if rows[i].Selectable() {
			picked = append(picked, rows[i])
		}
	}
	return picked
}

func (a *App) startComment() tea.Cmd {
	file := a.currentFile()
	rows := a.rows()
	if a.focus != FocusDiff || file == nil || a.cursor >= len(rows) || !rows[a.cursor].Selectable() {
		return nil
	}
	var existing *Comment
	if a.mode != ModeVisual {
		existing = a.commentAt(a.cursor)
	}
	if existing != nil {
		a.editing = existing
		a.editingRows = a.selectedRows(a.commentRange(file, existing))
		return a.openEditor(existing.Text)
	}
	first, last := a.Selection()
	picked := a.selectedRows(first, last)
	a.editing = &Comment{
		Path:    file.Path,
		Base:    a.base().Ref,
		From:    picked[0].Key(),
		To:      picked[len(picked)-1].Key(),
		Label:   Label(file.Path, picked),
		Snippet: Snippet(picked),
	}
	a.editingRows = picked
	return a.openEditor("")
}

func (a *App) startGeneralComment() tea.Cmd {
	a.editing = nil
	for _, comment := range a.comments {
		if comment.General() {
			a.editing = comment
		}
	}
	if a.editing == nil {
		a.editing = &Comment{Label: "General"}
	}
	a.editingRows = nil
	return a.openEditor(a.editing.Text)
}

func (a *App) openEditor(text string) tea.Cmd {
	editor := textarea.New()
	editor.ShowLineNumbers = false
	editor.Prompt = ""
	editor.Placeholder = "Comment for Claude"
	editor.EndOfBufferCharacter = ' '
	editor.CharLimit = 0
	editor.MaxHeight = 0
	styles := editor.Styles()
	styles.Focused.CursorLine = lipgloss.NewStyle()
	styles.Focused.Base = lipgloss.NewStyle()
	styles.Blurred.Base = lipgloss.NewStyle()
	editor.SetStyles(styles)
	editor.SetWidth(a.popupInner())
	editor.SetHeight(editorHeight)
	editor.SetValue(text)
	a.editor = editor
	a.editingText = text
	a.discardArmed = false
	a.mode = ModeInsert
	return a.editor.Focus()
}

func (a *App) insertKey(key string, msg tea.KeyPressMsg) tea.Cmd {
	switch key {
	case "esc":
		a.finishComment(strings.TrimSpace(a.editor.Value()))
		return nil
	case "ctrl+c":
		changed := strings.TrimSpace(a.editor.Value()) != strings.TrimSpace(a.editingText)
		if changed && !a.discardArmed {
			a.discardArmed = true
			return nil
		}
		if a.commentIndex(a.editing) >= 0 {
			a.status = "Changes discarded"
		} else {
			a.status = "Comment discarded"
		}
		a.closeEditor()
		return nil
	}
	a.discardArmed = false
	return a.forwardToEditor(msg)
}

func (a *App) forwardToEditor(msg tea.Msg) tea.Cmd {
	if a.mode != ModeInsert {
		return nil
	}
	var cmd tea.Cmd
	a.editor, cmd = a.editor.Update(msg)
	return cmd
}

func (a *App) finishComment(text string) {
	comment := a.editing
	index := a.commentIndex(comment)
	if text == "" {
		if index >= 0 {
			a.removeComment(index)
			a.status = "Comment removed  u undo"
		}
	} else {
		comment.Text = text
		if index < 0 {
			a.comments = append(a.comments, comment)
		}
		a.status = fmt.Sprintf("%d draft %s", len(a.comments), plural(len(a.comments), "comment"))
	}
	a.saveDrafts()
	a.closeEditor()
}

func (a *App) commentIndex(comment *Comment) int {
	for i, c := range a.comments {
		if c == comment {
			return i
		}
	}
	return -1
}

func (a *App) closeEditor() {
	a.editing = nil
	a.editingRows = nil
	a.editingText = ""
	a.discardArmed = false
	a.mode = ModeNormal
	a.anchor = noRow
}

func (a *App) deleteComment() {
	comment := a.commentAt(a.cursor)
	if comment == nil {
		a.status = "No comment on this line"
		return
	}
	a.removeComment(a.commentIndex(comment))
	a.saveDrafts()
	a.status = "Comment deleted  u undo"
}

func (a *App) removeComment(index int) {
	a.lastDeleted = a.comments[index]
	a.lastDeletedIndex = index
	a.comments = slices.Delete(a.comments, index, index+1)
}

func (a *App) undoDelete() {
	if a.lastDeleted == nil {
		a.status = "Nothing to undo"
		return
	}
	a.comments = slices.Insert(a.comments, min(a.lastDeletedIndex, len(a.comments)), a.lastDeleted)
	a.lastDeleted = nil
	a.saveDrafts()
	a.status = "Comment restored"
}

func (a *App) codeWidth() int {
	return max(a.diffWidth()-gutterWidth, 1)
}

func (a *App) scrollSideways(delta int) {
	longest := 0
	for _, row := range a.rows() {
		if row.Selectable() {
			longest = max(longest, ansi.StringWidth(clean(row.Text)))
		}
	}
	a.hscroll = clamp(a.hscroll+delta, 0, max(longest-1, 0))
}

func (a *App) saveDrafts() {
	if err := a.drafts.Save(a.comments); err != nil {
		a.status = "Saving drafts failed: " + err.Error()
	}
}

func (a *App) askSubmit() {
	if len(a.comments) == 0 {
		a.status = "No comments to submit"
		return
	}
	a.mode = ModeConfirm
	a.status = fmt.Sprintf("Submit %d %s to Claude? y/n", len(a.comments), plural(len(a.comments), "comment"))
}

func (a *App) confirmKey(key string) tea.Cmd {
	a.mode = ModeNormal
	if key != "y" && key != "Y" {
		a.status = "Not submitted"
		return nil
	}
	if err := a.send(ReviewMessage(a.comments, a.base(), a.bases)); err != nil {
		a.status = "Submit failed: " + err.Error()
		return nil
	}
	a.sent = len(a.comments)
	a.comments = nil
	a.saveDrafts()
	return tea.Quit
}

func (a *App) helpKey(key string) {
	switch key {
	case "j", "down":
		a.helpScroll++
	case "k", "up":
		a.helpScroll--
	default:
		a.mode = a.modeBeforeHelp
	}
}

func (a *App) handleMouse(msg tea.MouseMsg) {
	mouse := msg.Mouse()
	if a.mode == ModeHelp {
		if _, ok := msg.(tea.MouseClickMsg); ok {
			a.mode = a.modeBeforeHelp
		}
		return
	}
	if a.mode == ModeInsert || a.mode == ModeConfirm || a.mode == ModeSearch {
		return
	}
	if _, ok := msg.(tea.MouseMotionMsg); ok {
		x, width := a.outputBadge()
		a.hovered = width > 0 && mouse.Y == 0 && mouse.X >= x && mouse.X < x+width
	}
	area, offset := a.hit(mouse.X, mouse.Y)
	switch msg.(type) {
	case tea.MouseWheelMsg:
		delta := 1
		if mouse.Button == tea.MouseWheelUp {
			delta = -1
		}
		switch {
		case mouse.Button == tea.MouseWheelLeft:
			a.scrollSideways(-sideStep)
		case mouse.Button == tea.MouseWheelRight:
			a.scrollSideways(sideStep)
		case area == FocusFiles:
			a.moveFile(delta)
		default:
			a.moveCursor(delta * wheelStep)
		}
	case tea.MouseReleaseMsg:
		a.dragFrom = noRow
	case tea.MouseMotionMsg:
		if a.dragFrom != noRow && area == FocusDiff && offset >= 0 {
			a.dragTo(offset)
		}
	case tea.MouseClickMsg:
		if mouse.Button != tea.MouseLeft || offset < 0 {
			return
		}
		if area == FocusFiles {
			a.clickFile(offset)
		} else {
			a.clickDiff(offset, mouse.Mod.Contains(tea.ModShift))
		}
	}
}

func (a *App) hit(x, y int) (Focus, int) {
	if a.stacked() {
		if y >= 1 && y <= a.filesRows() {
			return FocusFiles, y - 1
		}
		diffTop := a.filesRows() + 2
		if y >= diffTop-1 {
			return FocusDiff, clamp(y-diffTop, 0, a.diffRows()-1)
		}
		return FocusDiff, -1
	}
	if x < a.filesWidth() && y >= 1 && y <= a.bodyHeight() {
		return FocusFiles, y - 1
	}
	if x > a.filesWidth() {
		return FocusDiff, clamp(y-1, 0, a.bodyHeight()-1)
	}
	return FocusDiff, -1
}

func (a *App) clickFile(offset int) {
	index := a.filesScroll + offset
	if index >= len(a.files) {
		return
	}
	a.selectFile(index, false)
	a.focus = FocusFiles
}

func (a *App) rowAt(offset int) int {
	lines := a.displayLines()
	index := a.diffScroll + offset
	if index < 0 || index >= len(lines) {
		return noRow
	}
	row := lines[index].row
	if row == noRow {
		return noRow
	}
	if a.rows()[row].Selectable() {
		return row
	}
	return a.nextSelectable(row, 1)
}

func (a *App) clickDiff(offset int, shift bool) {
	index := a.rowAt(offset)
	if index == noRow {
		return
	}
	a.focus = FocusDiff
	now := a.now()
	double := a.lastClickRow == index && now.Sub(a.lastClickTime) < doubleClickTimeout
	a.lastClickRow, a.lastClickTime = index, now
	if shift {
		if a.anchor == noRow {
			a.anchor = a.cursor
		}
		a.mode = ModeVisual
		a.cursor = index
		return
	}
	if a.mode == ModeVisual && !double {
		a.mode = ModeNormal
	}
	if !double {
		a.anchor = noRow
	}
	a.cursor = index
	a.dragFrom = index
	if double {
		a.lastClickRow = noRow
		a.dragFrom = noRow
		a.startComment()
	}
}

func (a *App) dragTo(offset int) {
	index := a.rowAt(offset)
	if index == noRow {
		return
	}
	a.cursor = index
	if index == a.dragFrom && a.mode != ModeVisual {
		return
	}
	a.mode = ModeVisual
	a.anchor = a.dragFrom
}

func (a *App) stacked() bool {
	return a.width < stackBelowWidth
}

func (a *App) bodyHeight() int {
	return max(a.height-2, 1)
}

func (a *App) filesRows() int {
	if !a.stacked() {
		return a.bodyHeight()
	}
	return min(max(len(a.files), 1), max(a.bodyHeight()/4, 3), max(a.bodyHeight()-2, 1))
}

func (a *App) diffRows() int {
	if a.stacked() {
		return max(a.bodyHeight()-a.filesRows()-1, 1)
	}
	return a.bodyHeight()
}

func (a *App) halfPage() int {
	return max(a.diffRows()/2, 1)
}

func (a *App) filesWidth() int {
	if a.stacked() {
		return a.width
	}
	longest := 10
	for _, file := range a.files {
		longest = max(longest, ansi.StringWidth(file.Path))
	}
	return clamp(longest+8, 20, max(a.width/3, 20))
}

func (a *App) diffWidth() int {
	if a.stacked() {
		return a.width
	}
	return max(a.width-a.filesWidth()-1, 10)
}

func (a *App) Render() string {
	lines := []string{a.header()}
	if a.stacked() {
		lines = append(lines, a.filesPane(a.filesRows())...)
		lines = append(lines, renderLine([]Segment{seg(strings.Repeat("─", a.width), fgDim)}, a.width, bgNone))
		lines = append(lines, a.diffPane(a.diffRows())...)
	} else {
		files := a.filesPane(a.filesRows())
		diff := a.diffPane(a.diffRows())
		separator := fgDim + "│" + reset
		for i := range a.bodyHeight() {
			lines = append(lines, files[i]+separator+diff[i])
		}
	}
	lines = append(lines, a.statusBar())
	var box []string
	switch a.mode {
	case ModeInsert:
		box = a.popupLines()
	case ModeHelp:
		box = a.helpLines()
	}
	if box != nil {
		x := max((a.width-ansi.StringWidth(box[0]))/2, 0)
		overlay(lines, box, x, max((a.height-len(box))/2, 1))
	} else if a.hovered {
		tip := truncatePlain(" "+a.output+" ", a.width)
		x, width := a.outputBadge()
		overlay(lines, []string{renderLine([]Segment{seg(tip, fgTitle)}, ansi.StringWidth(tip), bgCursor)}, clamp(x+width-ansi.StringWidth(tip), 0, a.width), 1)
	}
	return strings.Join(lines, "\n")
}

func (a *App) header() string {
	text := fmt.Sprintf(" claude-review  %d files changed against %s  %d draft %s",
		len(a.files), a.base().Label, len(a.comments), plural(len(a.comments), "comment"))
	x, width := a.outputBadge()
	if width == 0 {
		return renderLine([]Segment{seg(text, fgTitle)}, a.width, bgBar)
	}
	left := renderLine([]Segment{seg(truncatePlain(text, x), fgTitle)}, x, bgBar)
	return left + renderLine([]Segment{seg(outputBadgeText(a.output), fgKey)}, width, bgBar)
}

func outputBadgeText(path string) string {
	id := []rune(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	return " → " + string(id[max(len(id)-7, 0):]) + " "
}

func (a *App) outputBadge() (int, int) {
	if a.output == "" {
		return 0, 0
	}
	width := ansi.StringWidth(outputBadgeText(a.output))
	if a.width < width+20 {
		return 0, 0
	}
	return a.width - width, width
}

func (a *App) filesPane(height int) []string {
	width := a.filesWidth()
	if a.fileIndex >= a.filesScroll+height {
		a.filesScroll = a.fileIndex - height + 1
	}
	if a.fileIndex < a.filesScroll {
		a.filesScroll = a.fileIndex
	}
	lines := make([]string, height)
	for i := range height {
		index := a.filesScroll + i
		if index >= len(a.files) {
			lines[i] = renderLine(nil, width, bgNone)
			continue
		}
		file := a.files[index]
		count := 0
		for _, comment := range a.comments {
			if comment.Path == file.Path {
				count++
			}
		}
		name := fgPlain
		if index == a.fileIndex {
			name = fgBold
		}
		segments := []Segment{seg(" "+string(file.Status)+" ", statusColor(file.Status)), seg(file.Path, name)}
		if count > 0 {
			segments = append(segments, seg(fmt.Sprintf(" (%d)", count), fgComment))
		}
		bg := bgNone
		if index == a.fileIndex {
			bg = bgCursor
			if a.focus == FocusFiles {
				bg = bgSelect
			}
		}
		lines[i] = renderLine(segments, width, bg)
	}
	return lines
}

func statusColor(status FileStatus) string {
	switch status {
	case StatusAdded, StatusUntracked:
		return fgAdd
	case StatusDeleted:
		return fgDel
	case StatusRenamed:
		return fgMeta
	}
	return fgHunk
}

func (a *App) displayLines() []displayLine {
	file := a.currentFile()
	if file == nil {
		return nil
	}
	anchored := map[int][]*Comment{}
	var lines []displayLine
	for _, comment := range a.comments {
		if comment.Path != file.Path {
			continue
		}
		if last := rowIndex(file, comment.To, a.sameBase(comment)); last != noRow {
			anchored[last] = append(anchored[last], comment)
		} else {
			lines = append(lines, commentLines(comment, noRow, true)...)
		}
	}
	for i := range file.Rows {
		lines = append(lines, displayLine{row: i})
		for _, comment := range anchored[i] {
			lines = append(lines, commentLines(comment, i, false)...)
		}
	}
	return lines
}

func commentLines(comment *Comment, anchor int, detached bool) []displayLine {
	title := comment.Label
	if detached {
		title += " (lines no longer in the diff)"
	}
	lines := []displayLine{{comment: true, row: anchor, text: "┌ " + title}}
	for _, text := range strings.Split(comment.Text, "\n") {
		lines = append(lines, displayLine{comment: true, row: anchor, text: "│ " + text})
	}
	return append(lines, displayLine{comment: true, row: anchor, text: "└"})
}

func (a *App) diffPane(height int) []string {
	width := a.diffWidth()
	lines := a.displayLines()
	out := make([]string, height)
	if len(lines) == 0 {
		for i := range height {
			var segments []Segment
			if i == 0 {
				segments = []Segment{seg("No changes", fgDim)}
			}
			out[i] = renderLine(segments, width, bgNone)
		}
		return out
	}
	cursorLine := 0
	for i, line := range lines {
		if !line.comment && line.row == a.cursor {
			cursorLine = i
			break
		}
	}
	margin := min(3, height/4)
	if cursorLine > a.diffScroll+height-1-margin {
		a.diffScroll = cursorLine - height + 1 + margin
	}
	if cursorLine < a.diffScroll+margin {
		a.diffScroll = cursorLine - margin
	}
	a.diffScroll = clamp(a.diffScroll, 0, max(len(lines)-height, 0))
	covered := a.coveredRows()
	first, last := a.Selection()
	rows := a.rows()
	for i := range height {
		index := a.diffScroll + i
		if index >= len(lines) {
			out[i] = renderLine(nil, width, bgNone)
			continue
		}
		line := lines[index]
		if line.comment {
			out[i] = renderLine([]Segment{seg("          ", fgPlain), seg(line.text, fgComment)}, width, bgComment)
			continue
		}
		row := rows[line.row]
		bg := rowBG(row)
		switch {
		case a.visualActive() && line.row >= first && line.row <= last:
			bg = bgSelect
		case line.row == a.cursor && a.focus == FocusDiff:
			bg = bgCursor
		}
		out[i] = renderLine(a.rowSegments(row, covered[line.row], a.hscroll), width, bg)
	}
	return out
}

func (a *App) coveredRows() map[int]bool {
	covered := map[int]bool{}
	file := a.currentFile()
	for _, comment := range a.comments {
		if comment.Path != file.Path {
			continue
		}
		first, last := a.commentRange(file, comment)
		if last == noRow {
			continue
		}
		for i := first; i <= last; i++ {
			covered[i] = true
		}
	}
	return covered
}

func rowBG(row Row) string {
	switch row.Kind {
	case RowAdd:
		return bgAdd
	case RowDel:
		return bgDel
	}
	return bgNone
}

func (a *App) rowSegments(row Row, covered bool, scroll int) []Segment {
	switch row.Kind {
	case RowHunk:
		return []Segment{seg(" ", fgPlain), seg(row.Text, fgHunk)}
	case RowMeta:
		return []Segment{seg(" ", fgPlain), seg(row.Text, fgMeta)}
	}
	mark := seg(" ", fgPlain)
	if covered {
		mark = seg("▎", fgComment)
	}
	sign := seg(" ", fgPlain)
	switch row.Kind {
	case RowAdd:
		sign = seg("+", fgAdd)
	case RowDel:
		sign = seg("-", fgDel)
	}
	gutter := seg(fmt.Sprintf("%5s %5s ", number(row.Old), number(row.New)), fgDim)
	code := a.codeSegments(row)
	if re := a.matchPattern(); re != nil {
		code = highlightMatches(code, row.Text, re)
	}
	if scroll > 0 {
		code = append([]Segment{seg(ellipsis, fgDim)}, dropCells(code, scroll+1)...)
	}
	return append([]Segment{mark, gutter, sign}, code...)
}

func number(n int) string {
	if n == 0 {
		return ""
	}
	return fmt.Sprint(n)
}

func (a *App) codeSegments(row Row) []Segment {
	file := a.currentFile()
	if a.highlighter != nil && file != nil {
		old, line := false, row.New
		if row.Kind == RowDel {
			old, line = true, row.Old
		}
		if found := a.highlighter.Segments(a.base().Ref, file.Path, old, line, row.Text); found != nil {
			return found
		}
	}
	return []Segment{seg(row.Text, fgPlain)}
}

func (a *App) popupWidth() int {
	return clamp(a.width-8, min(a.width, 24), 110)
}

func (a *App) popupInner() int {
	return max(a.popupWidth()-4, 10)
}

func (a *App) popupLines() []string {
	width, inner := a.popupWidth(), a.popupInner()
	var body []string
	shown := a.editingRows[:min(len(a.editingRows), popupSnippet)]
	for _, row := range shown {
		body = append(body, renderLine(a.rowSegments(row, false, 0), inner, rowBG(row)))
	}
	if hidden := len(a.editingRows) - len(shown); hidden > 0 {
		body = append(body, renderLine([]Segment{seg(fmt.Sprintf("… %d more lines", hidden), fgDim)}, inner, bgNone))
	}
	if len(body) > 0 {
		body = append(body, ruleLine)
	}
	editorLines := strings.Split(a.editor.View(), "\n")
	for i := range editorHeight {
		text := ""
		if i < len(editorLines) {
			text = ansi.Truncate(editorLines[i], inner, ellipsisNo)
		}
		body = append(body, pad(text, inner))
	}
	footer := seg("Esc save  Ctrl-C discard", fgDim)
	if a.discardArmed {
		footer = seg("Unsaved changes: Ctrl-C again discards them, Esc saves", fgComment)
	}
	body = append(body, ruleLine, renderLine([]Segment{footer}, inner, bgNone))
	return framed(" "+truncatePlain(a.editing.Label, width-6)+" ", body, width)
}

const ruleLine = "\x00rule"

func framed(title string, body []string, width int) []string {
	side := fgComment + "│" + reset
	lines := []string{fgComment + "╭─" + title + strings.Repeat("─", max(width-3-ansi.StringWidth(title), 0)) + "╮" + reset}
	for _, entry := range body {
		if entry == ruleLine {
			lines = append(lines, fgComment+"├"+strings.Repeat("─", width-2)+"┤"+reset)
		} else {
			lines = append(lines, side+" "+entry+" "+side)
		}
	}
	return append(lines, fgComment+"╰"+strings.Repeat("─", width-2)+"╯"+reset)
}

func helpSectionLines(section helpSection, width int) []string {
	lines := []string{renderLine([]Segment{seg(section.name, fgTitle)}, width, bgNone)}
	for _, entry := range section.entries {
		lines = append(lines, renderLine([]Segment{seg(fmt.Sprintf("%-16s", entry.keys), fgKey), seg(entry.description, fgPlain)}, width, bgNone))
	}
	return append(lines, renderLine(nil, width, bgNone))
}

func helpRows(inner int) []string {
	if inner < helpColumn*2+3 {
		var rows []string
		for _, section := range helpSections {
			rows = append(rows, helpSectionLines(section, inner)...)
		}
		return rows
	}
	column := (inner - 3) / 2
	sections := make([][]string, len(helpSections))
	for i, section := range helpSections {
		sections[i] = helpSectionLines(section, column)
	}
	split, best := 1, -1
	for i := 1; i < len(sections); i++ {
		left, right := 0, 0
		for j, s := range sections {
			if j < i {
				left += len(s)
			} else {
				right += len(s)
			}
		}
		if height := max(left, right); best < 0 || height < best {
			split, best = i, height
		}
	}
	var left, right []string
	for i, s := range sections {
		if i < split {
			left = append(left, s...)
		} else {
			right = append(right, s...)
		}
	}
	blank := renderLine(nil, column, bgNone)
	rows := make([]string, max(len(left), len(right)))
	for i := range rows {
		l, r := blank, blank
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		rows[i] = l + "   " + r
	}
	return rows
}

func (a *App) helpLines() []string {
	width := min(a.width-4, helpColumn*2+7)
	inner := width - 4
	rows := helpRows(inner)
	rows = rows[:len(rows)-1]
	capacity := max(a.height-6, 1)
	a.helpScroll = clamp(a.helpScroll, 0, max(len(rows)-capacity, 0))
	hint := "any key closes"
	if len(rows) > capacity {
		hint = "j/k scroll  any other key closes"
	}
	end := min(a.helpScroll+capacity, len(rows))
	var body []string
	for _, row := range rows[a.helpScroll:end] {
		body = append(body, pad(row, inner))
	}
	body = append(body, ruleLine, renderLine([]Segment{seg(hint, fgDim)}, inner, bgNone))
	return framed(" Keys ", body, width)
}

func (a *App) statusBar() string {
	var hints string
	switch a.mode {
	case ModeInsert:
		hints = "typing a comment"
	case ModeVisual:
		hints = "VISUAL  j/k extend  c comment  esc cancel"
	case ModeSearch:
		segments := []Segment{seg(" /"+a.searchInput, fgPlain), {Text: " ", BG: bgPrompt}}
		return renderLine(segments, a.width, bgBar)
	case ModeConfirm, ModeHelp:
		hints = ""
	default:
		if a.focus == FocusFiles {
			hints = "? help  S submit  b base  q quit  / search  j/k files  l/enter diff  ]f/[f next/prev file  C general comment"
		} else {
			hints = "? help  S submit  b base  q quit  / search  v select  c comment  dd delete  u undo  j/k ^d/^u gg/G  {/} hunks  ]f/[f files  ]c/[c comments  n/N matches  zh/zl scroll"
		}
	}
	if a.pending != "" {
		hints = a.pending + "…  waiting for the next key"
	}
	text, color := hints, fgDim
	if a.status != "" {
		text, color = a.status+"  "+hints, fgComment
	}
	return renderLine([]Segment{seg(" "+text, color)}, a.width, bgBar)
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

func clamp(v, low, high int) int {
	return max(low, min(v, high))
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
