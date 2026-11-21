package utils

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

/**
 * The AppComponent is an interface for a pointer to a component in
 * the application. This means that in our model, updates occur on
 * the component itself - so components must take pointer recievers
 * for the update method, instead of value recievers
 *
 * Example:
 * func (e *ExampleComponent) Update() to update the ExampleComponent
 * that implements the AppComponent interface.
 *
 * This allows us to ignore the Model copy that gets returned from an
 * Update that is called on a component (since it owns its own state)
 */
type AppComponent interface {
	Model() tea.Model
	Children() []ComponentNode
}

func asInteriorNode(a AppComponent) *ComponentInteriorNode {
	return &ComponentInteriorNode{
		Bounds: TerminalCellArea{}, // this isnt needed/might not be set on the app
		Update: func(m tea.Msg) []tea.Cmd {
			// NOTE: updates are directly propagated to children
			// within this update method, so doesnt need to compute
			// it here
			_, cmd := a.Model().Update(m)
			return []tea.Cmd{ cmd }
		},
		Children: a.Children(),
	}
}

/**
 * ComponentNode is a sealed interface representing the value that a
 * component node has.
 * 
 * Our marker function isComponent() should only be implemented on pointer
 * recievers, so the compiler can enforce that our interface holds pointers
 * instead of copied structs
 */
type ComponentNode interface { isComponent() }

// A ComponentLeafNode is a function (non pure) over its parents state. ComputeState
// must take a pointer to the parent of the leaf, and it CAN update its parent in-place
// with View information that may be relevant for its parents message handlers
type ComponentLeafNode struct {
	// Leaves will be drawn per message, so ensure to do any
	// heavy computation in the instantiation of the parent - leaving
	// this method only for drawing and state updates
	Draw func() []*lipgloss.Layer 
}
func (*ComponentLeafNode) isComponent() {}

// A ComponentInteriorNode holds mutable contains some state S,
// which holds any of the component state that should survice
// across frames.
// 
// An InteriorNode has children, that can either themselves be
// interior nodes, or can be leaf nodes. A leaf node child uses
// its parent's State to compute the View layers for the component,
// and may also update its parent's state during this computation
// 
// The InteriorNode exposes an explicit Update method, which is for
// updates that are propagated from the App cycle itself. These are
// propagated down to all children that are also interior nodes, and
// these updates themselves can also bubble up a list of commands that
// can be bubble back up to the App - to be batched and distributed back
// out at some future draw cycle
type ComponentInteriorNode struct {
	// Bounds are the maximum bounds that this component (and thus its
	// children), can occupy
	Bounds TerminalCellArea
	// Children are pointers to the node descendants of this node.
	// This is usually either multiple interior nodes, or a single
	// leaf node that holds a method to compute the render state based
	// on this nodes state
	Children []ComponentNode
	// Update should CLOSE OVER the component state,
	// so State doesn't need to be stored on a struct field
	// 
	// ALL state updates (from app or from leaves), should go through
	// this method...since no one but the components node itself has
	// access to its state
	Update func(tea.Msg) []tea.Cmd
	// Interior nodes can optionally provide a writer - which can be used
	// for the app to send write updates to the componenet
	Writer Writeable
}
func (*ComponentInteriorNode) isComponent() {}

/**
 * Returns the Writeable component for which this terminal cell (X,Y) is
 * contained within
 * 
 * Will return at most one Writeable, which can be used to set app level
 * focus based on click events
 */
func UpdateFocus(app AppComponent, X, Y int) Writeable {
	root := asInteriorNode(app)
	extractWriteable := func(node ComponentNode) []Writeable {
		switch c := node.(type) {
			case *ComponentInteriorNode:
				if c.Writer != nil && c.Writer.IsInsideBounds(X,Y) {
					return []Writeable{ c.Writer }
				}
		}
		return nil
	}
	writers := traverseInternal(root, extractWriteable)
	if writers != nil {
		// in the case there are overlapping writers, we just
		// arbritrarily choose the first one we find for now
		return writers[0]
	}
	return nil
}

/**
 * GetLeaves retrieves all renderable layers on the page for the given
 * app state starting at the provided root component
 * 
 * NOTE: this retrieval makes calls to each components ComputeState method, and so
 * it can cause state updates. This wont matter for this frame, just worth noting 
 * where we choose to depart from traditional Elm architecture
 */
func GetLeaves(root ComponentNode) []*lipgloss.Layer {	
	extractLeaf := func(node ComponentNode) []*lipgloss.Layer {
		switch c := node.(type) {
			case *ComponentLeafNode:
				return c.Draw()
		}
		return nil
	}
	return traverseInternal(root, extractLeaf)
}

/**
 * PropagateUpdate will send out an update to all interior nodes in the tree
 * from this node
 */
func PropagateUpdate(root ComponentNode, msg tea.Msg) []tea.Cmd {
	propagate := func(node ComponentNode) []tea.Cmd {
		switch c := node.(type) {
			case *ComponentInteriorNode:
				return c.Update(msg)
		}
		return nil
	}
	return traverseInternal(root, propagate)
}

/**
 * Propagates an update from the app component itself to ALL mounted
 * nodes
 */
func PropagateAppUpdate(app AppComponent, msg tea.Msg) []tea.Cmd {
	root := asInteriorNode(app)
	return PropagateUpdate(root, msg)
}

func RenderApp(app AppComponent) tea.View {
	root := asInteriorNode(app)
	return tea.NewView(
		lipgloss.NewCompositor(GetLeaves(root)...).Render(),
	)
}

/**
 * traverseInternal will compute some function f as a function of a node and its
 * parent, and will apply this function to ALL nodes in the component tree in a
 * depth-first traversal
 * 
 * parent is subtyped as an interior node just to make life easier for callers
 * since you cant have a leaf node thats a parent. You can use this is you want
 * to define a function of a parent to child relationship - like calling ComputeState
 * on a leaf node for example
 */
func traverseInternal[T any](
	root ComponentNode,
	f func(ComponentNode) []T,
) []T {
	values := []T{}
	switch curr := root.(type) {
		case *ComponentInteriorNode:
			// apply the function to the parent before propagating it to
			// children
			values = append(values, f(root)...)
			for _, child := range curr.Children {
				values = append(values, traverseInternal(child, f)...)
			}
		case *ComponentLeafNode:
			values = append(values, f(root)...)
		default:
			panic("should never reach this case")
	}
	
	return values
}


