package viewsiface

import "github.com/aiviarium/sparrow/go/value"

// The model of sparrow.views (sparrow.views.model) as plain Go types, each a
// type of the interface: a field's `sp` tag is its tag there, and codec.go
// converts them to and from Sparrow values. A struct field that is empty, a
// nil pointer, a zero enum value and a false flag are left out of the value,
// unless the tag says `req`; a nil slice is a list or a path left out, and a
// slice that isn't nil but empty an empty one. A union is a struct whose
// first field is its Tag, and whose field of that tag holds the variant.

// The variant tags of the unions.
const (
	ElementText uint64 = iota
	ElementShow
	ElementForm
	ElementAction
	ElementLink
	ElementSection
	ElementCollection
	ElementRecord
	ElementContent
	ElementMetric
	ElementNotice
	ElementTabs
	ElementEmbed
	ElementStack
	ElementGrid
	ElementCard
	ElementSplit
	ElementDivider
	ElementInput
	ElementMedia
	ElementIcon
	ElementMenu
)

const (
	SourceItem uint64 = iota
	SourceInput
	SourceValue
	SourceState
	SourceRead
	SourceCompute
)

const (
	LiteralBool uint64 = iota
	LiteralInt
	LiteralText
)

const (
	ConditionHolds uint64 = iota
	ConditionCompare
	ConditionNot
	ConditionAll
	ConditionAny
)

const (
	UpdateView uint64 = iota
	UpdatePatch
)

const (
	PatchInsert uint64 = iota
	PatchReplace
	PatchRemove
	PatchSet
)

// The values of the enums of the interface are its sigils: a zero value is
// none.
type (
	CompareOp uint64
	TextRole  uint64
	Emphasis  uint64
	Present   uint64
	Control   uint64
	Axis      uint64
	Align     uint64
	Justify   uint64
	Density   uint64
	Width     uint64
	MediaSize uint64
	Layout    uint64
	Tone      uint64
	NodeKind  uint64
	Purpose   uint64
	OpenMode  uint64
)

const (
	OpEquals CompareOp = 64 + iota
	OpLess
	OpGreater
)

const (
	TextHeading TextRole = 67 + iota
	TextSubheading
	TextBody
	TextCaption
	TextQuote
)

const (
	EmphasisPrimary Emphasis = 72 + iota
	EmphasisSecondary
	EmphasisQuiet
	EmphasisDanger
)

const (
	PresentPage Present = 76 + iota
	PresentInline
	PresentDialog
	PresentSheet
)

const (
	ControlText Control = 80 + iota
	ControlMultiline
	ControlMarkdown
	ControlCode
	ControlSecret
	ControlChoice
	ControlToggle
	ControlNumber
	ControlDate
	ControlTime
	ControlDateTime
	ControlFile
	ControlHex
	ControlSlider
)

const (
	AxisVertical Axis = 94 + iota
	AxisHorizontal
)

const (
	AlignStart Align = 96 + iota
	AlignCenter
	AlignEnd
	AlignStretch
)

const (
	JustifyStart Justify = 100 + iota
	JustifyCenter
	JustifyEnd
	JustifyBetween
)

const (
	DensityCompact Density = 104 + iota
	DensityRegular
	DensitySpacious
)

const (
	WidthNarrow Width = 107 + iota
	WidthMedium
	WidthWide
)

const (
	SizeIcon MediaSize = 110 + iota
	SizeAvatar
	SizeSmall
	SizeMedium
	SizeLarge
	SizeBanner
)

const (
	LayoutList Layout = 116 + iota
	LayoutTable
	LayoutGrid
	LayoutTree
	LayoutTimeline
	LayoutBoard
	LayoutLog
)

const (
	ToneNeutral Tone = 123 + iota
	ToneInfo
	TonePositive
	ToneCaution
	ToneCritical
)

const (
	NodePage NodeKind = 128 + iota
	NodeArea
	NodeCollection
	NodeSet
)

const (
	PurposeHome Purpose = 132 + iota
	PurposeBrowse
	PurposeOperate
	PurposeConfigure
)

const (
	OpensTab OpenMode = 136 + iota
	OpensKeep
	OpensSplit
)

// View is what a renderer draws for one facet (sparrow.views.model.view).
type View struct {
	Title   string    `sp:"0"` // the facet's when empty
	Summary string    `sp:"1"`
	Icon    string    `sp:"2"`
	Input   uint64    `sp:"3"` // the TypeId of the view's input; none when 0
	State   []State   `sp:"4"`
	Actions []Element `sp:"5"`
	Body    []Element `sp:"6,req"`
	Width   Width     `sp:"7"`
	Fill    bool      `sp:"8"`
	// Rest is the title of the section the hub's views facet appends with what
	// a derived main view has for the methods the view names nowhere
	// (sparrow.views.serving.authored_served.rest_appended); none when empty.
	Rest  string `sp:"9"`
	Reads []Read `sp:"10"`
}

// State is a value a view keeps while it is shown (sparrow.views.state).
type State struct {
	Name    string  `sp:"0,req"`
	Type    uint64  `sp:"1,req"`
	Many    bool    `sp:"2"`
	Initial *Source `sp:"3"`
}

// Element is one part of a view: Tag names the variant, and the field of
// that tag holds it. A variant this version doesn't know decodes with its Tag
// alone.
type Element struct {
	Tag        uint64
	Text       Text       `sp:"0"`
	Show       Show       `sp:"1"`
	Form       Form       `sp:"2"`
	Action     Action     `sp:"3"`
	Link       ViewLink   `sp:"4"`
	Section    Section    `sp:"5"`
	Collection Collection `sp:"6"`
	Record     Record     `sp:"7"`
	Content    Content    `sp:"8"`
	Metric     Metric     `sp:"9"`
	Notice     Notice     `sp:"10"`
	Tabs       Tabs       `sp:"11"`
	Embed      Embed      `sp:"12"`
	Stack      Stack      `sp:"13"`
	Grid       Grid       `sp:"14"`
	Card       Card       `sp:"15"`
	Split      Split      `sp:"16"`
	Divider    Divider    `sp:"17"`
	Input      Input      `sp:"18"`
	Media      Media      `sp:"19"`
	Icon       Icon       `sp:"20"`
	Menu       Menu       `sp:"21"`
}

// Common is what every element has: its id, and the condition it's shown on.
type Common struct {
	ID   string     `sp:"0"`
	When *Condition `sp:"1"`
}

// Condition is a test of the values at hand (sparrow.views.state.conditions).
type Condition struct {
	Tag     uint64
	Holds   Source      `sp:"0"`
	Compare Comparison  `sp:"1"`
	Not     *Condition  `sp:"2"`
	All     []Condition `sp:"3"`
	Any     []Condition `sp:"4"`
}

// Comparison compares a value at hand with a literal.
type Comparison struct {
	Source Source    `sp:"0,req"`
	Op     CompareOp `sp:"1"`
	Value  Literal   `sp:"2,req"`
}

// Text is a paragraph of a view.
type Text struct {
	Common
	Text  string   `sp:"2,req"`
	Role  TextRole `sp:"3"`
	Parts []Source `sp:"4"`
}

// Call is a call of a method of the facet, with the parts of its input the
// view sets.
type Call struct {
	Method uint64   `sp:"0,req"`
	Set    []Assign `sp:"1"`
}

// Assign sets the part of an input its To path reaches.
type Assign struct {
	To   []uint64 `sp:"0,req"`
	From Source   `sp:"1,req"`
}

// Source is a value at hand: Tag names the variant.
type Source struct {
	Tag     uint64
	Item    []uint64    `sp:"0"`
	Input   []uint64    `sp:"1"`
	Value   Literal     `sp:"2"`
	State   StateRef    `sp:"3"`
	Read    StateRef    `sp:"4"`
	Compute *Expression `sp:"5"`
}

// Read is a shared call scoped to one open view (sparrow.views.reactive.dependencies).
type Read struct {
	Name string `sp:"0,req"`
	Call Call   `sp:"1,req"`
}

// Expression is one typed value operation (sparrow.views.reactive.operations).
type Expression struct {
	Op   string   `sp:"0,req"`
	Args []Source `sp:"1,req"`
}

// StateRef is the part of a view's state its path reaches.
type StateRef struct {
	Name string   `sp:"0,req"`
	Path []uint64 `sp:"1"`
}

// Literal is a value a view writes: Tag names which of Bool, Int and Text.
type Literal struct {
	Tag  uint64
	Bool bool   `sp:"0"`
	Int  int64  `sp:"1"`
	Text string `sp:"2"`
}

// Write sets a view's state once a command succeeds.
type Write struct {
	State string  `sp:"0,req"`
	From  *Source `sp:"1"`
}

// Show is a value to show.
type Show struct {
	Common
	Call    *Call    `sp:"2"` // the item at hand, or From, when nil
	From    *Source  `sp:"3"`
	Display *Display `sp:"4"`
}

// Display is how a value is shown.
type Display struct {
	Path     []uint64   `sp:"0"`
	Fields   [][]uint64 `sp:"1"`
	Latest   bool       `sp:"2"`
	Each     []Element  `sp:"3"`
	Key      []uint64   `sp:"4"` // a stream's items are kept by the part it reaches; none when nil
	Remove   []uint64   `sp:"5"` // the part of an item that holds the key to drop; none when nil
	Template bool       `sp:"6"`
}

// Command is what an action and a form share.
type Command struct {
	Common
	Call     *Call      `sp:"2"`
	Label    string     `sp:"3"`
	Icon     string     `sp:"4"`
	Emphasis Emphasis   `sp:"5"`
	Menu     bool       `sp:"6"`
	Enabled  *Condition `sp:"7"`
	Confirm  string     `sp:"8"`
	Result   *Display   `sp:"9"`
	Then     *ViewLink  `sp:"10"`
	Write    []Write    `sp:"11"`
}

// Action is a command a person makes by pressing one button.
type Action struct {
	Command
	Undo    *Call    `sp:"12"`
	Refresh []string `sp:"13"`
	Failure []Write  `sp:"14"`
}

// Form is a command whose input a person fills in.
type Form struct {
	Command
	Fields  []FormField `sp:"12"`
	Load    *Call       `sp:"13"`
	Initial []Assign    `sp:"14"`
	Present Present     `sp:"15"`
	Steps   []Step      `sp:"16"`
	Summary string      `sp:"17"`
	Submit  string      `sp:"18"`
	Refresh []string    `sp:"19"`
	Failure []Write     `sp:"20"`
}

// Step is one step of a form filled in steps.
type Step struct {
	Title   string      `sp:"0"`
	Summary string      `sp:"1"`
	Fields  []FormField `sp:"2,req"`
}

// FormField is one entry of a form.
type FormField struct {
	Path        []uint64    `sp:"0,req"`
	Label       string      `sp:"1"`
	Help        string      `sp:"2"`
	Control     Control     `sp:"3"`
	Options     *Collection `sp:"4"`
	Choices     []Choice    `sp:"5"`
	State       string      `sp:"6"`
	Placeholder string      `sp:"7"`
	When        *Condition  `sp:"8"`
	Parameters  *Parameters `sp:"9"`
}

// Parameters asks for a map by the fields of a selected facet's input.
type Parameters struct {
	Facet    []uint64 `sp:"0,req"`
	Method   uint64   `sp:"1,req"`
	Input    []uint64 `sp:"2,req"`
	Variants string   `sp:"3"`
}

// Choice is one value an entry offers.
type Choice struct {
	Value Literal `sp:"0,req"`
	Label string  `sp:"1"`
	Icon  string  `sp:"2"`
}

// ViewLink is a way to another view, of the view's own facet or, where
// Facet gives one, of another, or to a URL.
type ViewLink struct {
	Common
	View     string     `sp:"2"` // the facet's main view when empty
	Label    string     `sp:"3"`
	Icon     string     `sp:"4"`
	Input    *ViewInput `sp:"5"`
	Facet    *Source    `sp:"6"` // the view's own facet when nil
	Emphasis Emphasis   `sp:"7"`
	Menu     bool       `sp:"8"`
	Present  Present    `sp:"9"`
	URL      *Source    `sp:"10"`
	Parts    []Source   `sp:"11"`
}

// ViewInput is the input a link opens a view with: Type is its TypeId, none
// when 0, as for another facet's view.
type ViewInput struct {
	Type uint64   `sp:"0"`
	Set  []Assign `sp:"1,req"`
}

// Section is elements that belong together, under a title.
type Section struct {
	Common
	Title     string    `sp:"2"`
	Summary   string    `sp:"3"`
	Icon      string    `sp:"4"`
	Collapsed bool      `sp:"5"`
	Actions   []Element `sp:"6"`
	Emphasis  Emphasis  `sp:"7"`
	Body      []Element `sp:"8,req"`
}

// Embed is a web asset of the facet, run where the element is drawn
// (sparrow.views.code): Web is its name in the manifest, Height the CSS
// pixels to start with, none when 0, and Fallback what to draw wherever it
// doesn't run.
type Embed struct {
	Common
	Web      string    `sp:"2,req"`
	Height   uint64    `sp:"3"`
	Fallback []Element `sp:"4"`
}

// Tabs is sections one of which is shown at a time.
type Tabs struct {
	Common
	Tabs  []Section `sp:"2,req"`
	State string    `sp:"3"`
}

// Stack is elements in a row or a column.
type Stack struct {
	Common
	Axis    Axis      `sp:"2"`
	Wrap    bool      `sp:"3"`
	Align   Align     `sp:"4"`
	Justify Justify   `sp:"5"`
	Density Density   `sp:"6"`
	Body    []Element `sp:"7,req"`
	// Enhancements are other ways to draw Body, the one to prefer first
	// (sparrow.views.model.enhancements).
	Enhancements []Enhancement `sp:"8"`
	Capability   string        `sp:"9"`
	Arguments    []Argument    `sp:"10"`
}

// Argument supplies a value to a custom presentation.
type Argument struct {
	Name   string `sp:"0,req"`
	Source Source `sp:"1,req"`
}

// Enhancement is a way to draw a stack's elements with the variants it
// requires, by their names.
type Enhancement struct {
	Requires []string  `sp:"0,req"`
	Body     []Element `sp:"1,req"`
}

// Grid is elements as tiles.
type Grid struct {
	Common
	Columns uint64    `sp:"2"`
	Tile    Width     `sp:"3"`
	Density Density   `sp:"4"`
	Body    []Element `sp:"5,req"`
}

// Card is elements as one framed thing.
type Card struct {
	Common
	Title    string    `sp:"2"`
	Summary  string    `sp:"3"`
	Icon     string    `sp:"4"`
	Actions  []Element `sp:"5"`
	Emphasis Emphasis  `sp:"6"`
	Open     *ViewLink `sp:"7"`
	Body     []Element `sp:"8,req"`
}

// Split is panes side by side.
type Split struct {
	Common
	Panes []Pane `sp:"2,req"`
}

// Pane is one pane of a split.
type Pane struct {
	Common
	Title string    `sp:"2"`
	Width Width     `sp:"3"`
	Body  []Element `sp:"4,req"`
}

// Divider is a line between elements.
type Divider struct {
	Common
	Label string `sp:"2"`
}

// Input is an entry that sets a view's state.
type Input struct {
	Common
	State       string      `sp:"2,req"`
	Label       string      `sp:"3"`
	Help        string      `sp:"4"`
	Control     Control     `sp:"5"`
	Options     *Collection `sp:"6"`
	Choices     []Choice    `sp:"7"`
	Placeholder string      `sp:"8"`
	Min         *Literal    `sp:"9"`
	Max         *Literal    `sp:"10"`
	Step        *Literal    `sp:"11"`
}

// Media is an image, a video or a sound.
type Media struct {
	Common
	URL       Source    `sp:"2,req"`
	MediaType string    `sp:"3"`
	Alt       string    `sp:"4"`
	Size      MediaSize `sp:"5"`
}

// Icon is an icon alone.
type Icon struct {
	Common
	Name  string `sp:"2,req"`
	Tone  Tone   `sp:"3"`
	Label string `sp:"4"`
}

// Menu is commands behind one button.
type Menu struct {
	Common
	Label    string    `sp:"2,req"`
	Icon     string    `sp:"3"`
	Emphasis Emphasis  `sp:"4"`
	Items    []Element `sp:"5,req"`
}

// Collection is things of one kind, from a call or the item at hand.
type Collection struct {
	Common
	Call         *Call       `sp:"2"`
	Path         []uint64    `sp:"3"`
	Key          []uint64    `sp:"4"`
	Remove       []uint64    `sp:"5"`
	Item         *Item       `sp:"6"`
	Columns      [][]uint64  `sp:"7"`
	Layout       Layout      `sp:"8"`
	Parent       []uint64    `sp:"9"`
	Group        []uint64    `sp:"10"`
	Open         *ViewLink   `sp:"11"`
	Actions      []Element   `sp:"12"`
	Commands     []Element   `sp:"13"`
	Bulk         []Element   `sp:"14"`
	GroupActions []Element   `sp:"15"`
	Add          *Form       `sp:"16"`
	Query        []uint64    `sp:"17"`
	Filters      []FormField `sp:"18"`
	Page         *Paging     `sp:"19"`
	Empty        string      `sp:"20"`
	Select       *Selection  `sp:"21"`
	Each         []Element   `sp:"22"`
	Sort         []Sort      `sp:"23"`
	Search       bool        `sp:"24"`
	Density      Density     `sp:"25"`
	Follow       *Follow     `sp:"26"`
	From         *Source     `sp:"27"`
}

// Follow resumes a read-only log from the last entry's key. After is
// relative to the call input, the other paths to an item of the stream.
type Follow struct {
	After []uint64 `sp:"0,req"`
	Done  []uint64 `sp:"1"`
	Total []uint64 `sp:"2"`
	Note  []uint64 `sp:"3"`
}

// Selection is the state a collection's chosen things are kept in.
type Selection struct {
	State string `sp:"0,req"`
	Many  bool   `sp:"1"`
}

// Sort is an order a person may sort a collection by.
type Sort struct {
	Path       []uint64 `sp:"0,req"`
	Label      string   `sp:"1"`
	Descending bool     `sp:"2"`
}

// Item is what plays which part in a thing's entry, each a path into the
// thing.
type Item struct {
	Title    []uint64   `sp:"0"`
	Subtitle []uint64   `sp:"1"`
	Summary  []uint64   `sp:"2"`
	Status   []uint64   `sp:"3"`
	Time     []uint64   `sp:"4"`
	Person   []uint64   `sp:"5"`
	Image    []uint64   `sp:"6"`
	Badges   [][]uint64 `sp:"7"`
}

// Paging is the parts of a call's input and result that turn its pages.
type Paging struct {
	Token []uint64 `sp:"0,req"`
	Next  []uint64 `sp:"1,req"`
}

// Record is one thing, from a call or the item at hand.
type Record struct {
	Common
	Call    *Call        `sp:"2"`
	Path    []uint64     `sp:"3"`
	Item    *Item        `sp:"4"`
	Groups  []FieldGroup `sp:"5"`
	Actions []Element    `sp:"6"`
	From    *Source      `sp:"7"`
}

// FieldGroup is fields of a record that belong together.
type FieldGroup struct {
	Title   string     `sp:"0"`
	Fields  [][]uint64 `sp:"1,req"`
	Columns uint64     `sp:"2"`
}

// Content is a body of text or bytes, drawn by its media type.
type Content struct {
	Common
	Call      *Call     `sp:"2"`
	Path      []uint64  `sp:"3"`
	MediaType string    `sp:"4"`
	Actions   []Element `sp:"5"`
	From      *Source   `sp:"6"`
}

// Metric is one value drawn large.
type Metric struct {
	Common
	Call  *Call    `sp:"2"`
	Path  []uint64 `sp:"3"`
	Label string   `sp:"4"`
	Of    []uint64 `sp:"5"`
	From  *Source  `sp:"6"`
}

// Notice is something to tell a person.
type Notice struct {
	Common
	Tone    Tone      `sp:"2,req"`
	Title   string    `sp:"3"`
	Text    string    `sp:"4,req"`
	Actions []Element `sp:"5"`
}

// ViewUpdate is what the stream of a view yields: the view, or a patch of
// the one shown (sparrow.views.state.patches).
type ViewUpdate struct {
	Tag   uint64
	View  View    `sp:"0"`
	Patch []Patch `sp:"1"`
}

// Patch is one change of a view shown.
type Patch struct {
	Tag     uint64
	Insert  Insert   `sp:"0"`
	Replace Element  `sp:"1"`
	Remove  string   `sp:"2"`
	Set     SetState `sp:"3"`
}

// Insert is elements added to a place of the view.
type Insert struct {
	Into     string    `sp:"0"`
	Before   string    `sp:"1"`
	Elements []Element `sp:"2,req"`
}

// SetState is a new value of a view's state: unset when Value is nil.
type SetState struct {
	Name  string         `sp:"0,req"`
	Value *value.Dynamic `sp:"1"`
}

// Navigation is the places of a navigation (sparrow.views.navigation).
type Navigation struct {
	Nodes []NavNode `sp:"0,req"`
}

// NavNode is one place of a navigation.
type NavNode struct {
	ID          string      `sp:"0,req"`
	Facet       string      `sp:"1"`
	Kind        NodeKind    `sp:"2,req"`
	Title       string      `sp:"3"`
	Icon        string      `sp:"4"`
	Summary     string      `sp:"5"`
	In          *NodeRef    `sp:"6"`
	For         *ThingKind  `sp:"7"`
	Purpose     Purpose     `sp:"8"`
	Group       string      `sp:"9"`
	Order       int64       `sp:"10"`
	Open        *ViewLink   `sp:"11"`
	Collection  *Collection `sp:"12"`
	Badge       *Badge      `sp:"13"`
	Keywords    []string    `sp:"14"`
	Opens       OpenMode    `sp:"15"`
	Files       []FileRoot  `sp:"16"`
	Destination string      `sp:"17"`
	Entries     string      `sp:"18"`
}

// NodeRef names the node another stands in.
type NodeRef struct {
	Node  string `sp:"0,req"`
	Facet string `sp:"1"`
}

// ThingKind is a kind of thing a node stands under.
type ThingKind struct {
	Kind  string `sp:"0,req"`
	Facet string `sp:"1"`
}

// Badge is a call whose value a node shows beside it.
type Badge struct {
	Call Call     `sp:"0,req"`
	Path []uint64 `sp:"1"`
}

// FileRoot is a folder of a sparrow.files facet a place opens.
type FileRoot struct {
	Facet *Source `sp:"0"`
	Path  *Source `sp:"1"`
	Label string  `sp:"2"`
}
