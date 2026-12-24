// This is for statements like '@a = append(@a, $x)' and 'a = append(a, $x)'.

package cst

import (
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/runtime"
	"github.com/johnkerl/pgpg/go/lib/pkg/asts"
)

// AppendAssignmentNode gives the same results as evaluating append(), which
// copies the array, and then assigning, which copies it again. That takes
// quadratic time when an array is built up one element at a time. So, if
// nothing has read the variable since the previous such statement stored an
// array there, then nothing else (e.g. an enclosing for-loop over the same
// array) can be holding a reference to that array, and we append in place.
type AppendAssignmentNode struct {
	assignment *AssignmentNode
	// lookUp gets the variable's value without marking it as having been read.
	// It returns nil if the variable hasn't been set.
	lookUp      func(state *runtime.State) *mlrval.Mlrval
	elementNode IEvaluable
}

// BuildAssignmentStatementNode returns an AppendAssignmentNode if the statement
// has the right form for that, else an AssignmentNode.
func (root *RootNode) BuildAssignmentStatementNode(astNode *asts.ASTNode) (IExecutable, error) {
	assignment, err := root.BuildAssignmentNode(astNode)
	if err != nil {
		return nil, err
	}

	lhs, rhs := astNode.Children[0], astNode.Children[1]
	callsite, ok := assignment.rvalueNode.(*BinaryFunctionCallsiteNode)
	if !ok || tokenLit(rhs) != "append" {
		return assignment, nil
	}
	if arrayNode := rhs.Children[0]; arrayNode.Type != lhs.Type || tokenLit(arrayNode) != tokenLit(lhs) {
		return assignment, nil
	}

	var lookUp func(state *runtime.State) *mlrval.Mlrval
	switch lvalueNode := assignment.lvalueNode.(type) {
	case *LocalVariableLvalueNode:
		lookUp = func(state *runtime.State) *mlrval.Mlrval {
			return state.Stack.Get(lvalueNode.stackVariable)
		}
	case *DirectOosvarValueLvalueNode:
		name := lvalueNode.lhsOosvarName.String()
		lookUp = func(state *runtime.State) *mlrval.Mlrval {
			return state.Oosvars.Get(name)
		}
	default:
		return assignment, nil
	}

	return &AppendAssignmentNode{assignment, lookUp, callsite.evaluable2}, nil
}

func (node *AppendAssignmentNode) Execute(state *runtime.State) (*BlockExitPayload, error) {
	array := node.lookUp(state)

	if array == nil || !array.IsUnreadArray() {
		blockExitPayload, err := node.assignment.Execute(state)
		if err != nil {
			return nil, err
		}
		// The assignment has stored a new copy, which nothing else refers to.
		if array = node.lookUp(state); array != nil {
			array.MarkArrayUnread()
		}
		return blockExitPayload, nil
	}

	// Evaluating the element can call a function which itself modifies the
	// variable. Marking the array as read keeps any append there from being done
	// in place, since here we need the array as it was beforehand.
	array.MarkArrayRead()
	element := node.elementNode.Evaluate(state).Copy()
	array.ArrayAppend(element)
	if node.lookUp(state) != array {
		return nil, node.assignment.lvalueNode.Assign(array, state)
	}
	array.MarkArrayUnread()
	return nil, nil
}
