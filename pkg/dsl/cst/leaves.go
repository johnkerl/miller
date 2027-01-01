// CST build/execute for AST leaf nodes

package cst

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/lib"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/runtime"
	"github.com/johnkerl/pgpg/go/lib/pkg/asts"
)

func (root *RootNode) BuildLeafNode(
	astNode *asts.ASTNode,
) (IEvaluable, error) {
	// The BNF uses empty slice for terminals. It may also produce reduced literal nodes
	// (float_literal, int_literal) with one child (the terminal).
	lib.InternalCodingErrorIf(len(astNode.Children) > 1)
	sval := tokenLit(astNode)
	if sval == "" && len(astNode.Children) == 1 {
		sval = tokenLit(astNode.Children[0])
	}

	switch astNode.Type {

	case asts.NodeType(NodeTypeDirectFieldValue):
		return root.BuildDirectFieldRvalueNode(tokenLitStripDollarOrAt(astNode)), nil
	case asts.NodeType(NodeTypeFullSrec):
		return root.BuildFullSrecRvalueNode(), nil

	case asts.NodeType(NodeTypeDirectOosvarValue):
		return root.BuildDirectOosvarRvalueNode(tokenLitStripDollarOrAt(astNode)), nil
	case asts.NodeType(NodeTypeFullOosvar):
		return root.BuildFullOosvarRvalueNode(), nil

	case asts.NodeType(NodeTypeLocalVariable):
		return root.BuildLocalVariableNode(sval), nil

	case asts.NodeType(NodeTypeStringLiteral):
		return root.BuildStringLiteralNode(sval), nil

	case asts.NodeType(NodeTypeBytesLiteral):
		return root.BuildBytesLiteralNode(sval), nil

	case asts.NodeType(NodeTypeRegex):
		// During the BNF parse all string literals -- "foo" or "(..)_(...)"
		// regexes etc -- are marked as asts.NodeType(NodeTypeStringLiteral). However, a
		// CST-build pre-pass relabels second argument to sub/gsub etc -- any
		// known regex positions -- from asts.NodeType(NodeTypeStringLiteral) to
		// asts.NodeType(NodeTypeRegex). The RegexLiteralNode is responsible for
		// handling backslash sequences for regex literals differently from
		// those for non-regex string literals.
		return root.BuildRegexLiteralNode(sval), nil

	case asts.NodeType(NodeTypeRegexCaseInsensitive):
		// PGPG: RegexCaseInsensitive has string_literal child. CompileMillerRegex
		// expects "a.*b"i format for case-insensitive; append "i" if not present.
		if sval == "" && astNode.Children != nil && len(astNode.Children) > 0 {
			sval = tokenLit(astNode.Children[0])
		}
		if sval != "" && !strings.HasSuffix(sval, "i") {
			sval = sval + "i"
		}
		return root.BuildRegexLiteralNode(sval), nil

	case asts.NodeType(NodeTypeIntLiteral):
		return root.BuildIntLiteralNode(sval)
	case asts.NodeType(NodeTypeFloatLiteral):
		return root.BuildFloatLiteralNode(sval)
	case asts.NodeType(NodeTypeBoolLiteral):
		return root.BuildBoolLiteralNode(sval), nil
	case asts.NodeType(NodeTypeNullLiteral):
		return root.BuildNullLiteralNode(), nil
	case asts.NodeType(NodeTypeContextVariable):
		return root.BuildContextVariableNode(astNode)
	case asts.NodeType(NodeTypeConstant):
		return root.BuildConstantNode(astNode)

	case asts.NodeType(NodeTypeArraySliceEmptyLowerIndex):
		return root.BuildArraySliceEmptyLowerIndexNode(astNode)
	case asts.NodeType(NodeTypeArraySliceEmptyUpperIndex):
		return root.BuildArraySliceEmptyUpperIndexNode(astNode)

	case asts.NodeType(NodeTypePanic):
		return root.BuildPanicNode(astNode)
	}

	// PGPG may use different type strings; try string comparison for known leaf types
	switch string(astNode.Type) {
	case "DirectFieldValue":
		return root.BuildDirectFieldRvalueNode(tokenLitStripDollarOrAt(astNode)), nil
	case "FullSrec":
		return root.BuildFullSrecRvalueNode(), nil
	case "DirectOosvarValue":
		return root.BuildDirectOosvarRvalueNode(tokenLitStripDollarOrAt(astNode)), nil
	case "BracedFieldValue":
		return root.BuildDirectFieldRvalueNode(tokenLitStripBraced(astNode)), nil
	case "FullOosvar":
		return root.BuildFullOosvarRvalueNode(), nil
	case "BracedOosvarValue":
		return root.BuildDirectOosvarRvalueNode(tokenLitStripBraced(astNode)), nil
	case "LocalVariable":
		return root.BuildLocalVariableNode(sval), nil
	case "string_literal":
		return root.BuildStringLiteralNode(sval), nil
	case "bytes_literal":
		return root.BuildBytesLiteralNode(sval), nil
	case "int_literal":
		return root.BuildIntLiteralNode(sval)
	case "float_literal":
		return root.BuildFloatLiteralNode(sval)
	case "bool_literal":
		return root.BuildBoolLiteralNode(sval), nil
	case "null_literal":
		return root.BuildNullLiteralNode(), nil
	case "RegexCaseInsensitive", "regex_case_insensitive":
		if sval == "" && astNode.Children != nil && len(astNode.Children) > 0 {
			sval = tokenLit(astNode.Children[0])
		}
		if sval != "" && !strings.HasSuffix(sval, "i") {
			sval = sval + "i"
		}
		return root.BuildRegexLiteralNode(sval), nil
	}

	// PGPG produces ctx_NF, ctx_NR, etc. as terminal types; treat as ContextVariable
	if strings.HasPrefix(string(astNode.Type), "ctx_") {
		return root.BuildContextVariableNode(astNode)
	}

	return nil, fmt.Errorf("at CST BuildLeafNode: unhandled AST node %s", string(astNode.Type))
}

type DirectFieldRvalueNode struct {
	fieldName string
}

func (root *RootNode) BuildDirectFieldRvalueNode(fieldName string) *DirectFieldRvalueNode {
	return &DirectFieldRvalueNode{
		fieldName: fieldName,
	}
}
func (node *DirectFieldRvalueNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	// For normal DSL use the CST validator will prohibit this from being
	// called in places the current record is undefined (begin and end blocks).
	// However in the REPL people can read past end of stream and still try to
	// print inrec attributes. Also, a UDF/UDS invoked from begin/end could try
	// to access the inrec, and that would get past the validator.
	if state.Inrec == nil {
		return mlrval.ABSENT.StrictModeCheck(state.StrictMode, "$*")
	}
	value := state.Inrec.Get(node.fieldName)
	if value == nil {
		return mlrval.ABSENT.StrictModeCheck(state.StrictMode, "$"+node.fieldName)
	}
	return value
}

type FullSrecRvalueNode struct {
}

func (root *RootNode) BuildFullSrecRvalueNode() *FullSrecRvalueNode {
	return &FullSrecRvalueNode{}
}
func (node *FullSrecRvalueNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	// For normal DSL use the CST validator will prohibit this from being
	// called in places the current record is undefined (begin and end blocks).
	// However in the REPL people can read past end of stream and still try to
	// print inrec attributes. Also, a UDF/UDS invoked from begin/end could try
	// to access the inrec, and that would get past the validator.
	if state.Inrec == nil {
		// In mlr script, after next() returns false, $* is boolean false.
		if state.AtEndOfStream {
			return mlrval.FromBool(false)
		}
		return mlrval.ABSENT.StrictModeCheck(state.StrictMode, "$*")
	}
	return mlrval.FromMap(state.Inrec)
}

type DirectOosvarRvalueNode struct {
	variableName string
}

func (root *RootNode) BuildDirectOosvarRvalueNode(variableName string) *DirectOosvarRvalueNode {
	return &DirectOosvarRvalueNode{
		variableName: variableName,
	}
}
func (node *DirectOosvarRvalueNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	value := state.Oosvars.Get(node.variableName)
	if value == nil {
		return mlrval.ABSENT.StrictModeCheck(state.StrictMode, "@"+node.variableName)
	}
	value.MarkArrayRead()
	return value
}

type FullOosvarRvalueNode struct {
}

func (root *RootNode) BuildFullOosvarRvalueNode() *FullOosvarRvalueNode {
	return &FullOosvarRvalueNode{}
}
func (node *FullOosvarRvalueNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromMap(state.Oosvars)
}

// TODO: rename this node-type.
// RHSes can be:
// * Local variables, like `x` in `x = 3`
// * Named user-defined functions, like `f` in `func f(a,b) { return b - a }`
// * Unnamed user-defined functions bound to local variables, like `f` in `f = func (a,b) { return b - a }`
// * Not yet but TODO: built-in functions like `f` in `f = sinh`.

type LocalVariableNode struct {
	stackVariable *runtime.StackVariable
	udfManager    *UDFManager
}

func (root *RootNode) BuildLocalVariableNode(variableName string) *LocalVariableNode {
	return &LocalVariableNode{
		stackVariable: runtime.NewStackVariable(variableName),
		udfManager:    root.udfManager,
	}
}
func (node *LocalVariableNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	value := state.Stack.Get(node.stackVariable)
	if value != nil {
		value.MarkArrayRead()
		return value
	}

	functionName := node.stackVariable.GetName()

	udf := node.udfManager.LookUpDisregardingArity(functionName)
	if udf != nil {
		return mlrval.FromFunction(udf, functionName)
	}

	// TODO: allow built-in functions as well. Needs some API-merging as a
	// prerequisite since UDFs and BIFs are managed in quite different
	// structures.

	return mlrval.ABSENT.StrictModeCheck(state.StrictMode, "local variable "+node.stackVariable.GetName())
}

// During the BNF parse all string literals -- "foo" or "(..)_(...)" regexes
// etc -- are marked as asts.NodeType(NodeTypeStringLiteral). However, a CST-build
// pre-pass relabels second argument to sub/gsub etc -- any known regex
// positions -- from asts.NodeType(NodeTypeStringLiteral) to asts.NodeType(NodeTypeRegex). The
// RegexLiteralNode is responsible for handling backslash sequences for
// regex literals differently from those for non-regex string literals.

type RegexLiteralNode struct {
	literal *mlrval.Mlrval
}

func (root *RootNode) BuildRegexLiteralNode(literal string) IEvaluable {
	return &RegexLiteralNode{
		literal: mlrval.FromString(literal),
	}
}

func (node *RegexLiteralNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return node.literal
}

// StringLiteralNode is for any string literal that doesn't have any "\0" ..
// "\9" in it.
type StringLiteralNode struct {
	literal *mlrval.Mlrval
}

// RegexCaptureReplacementNode is for any string literal that has any "\0" ..
// "\9" in it.  As of the original design of Miller, submatches are captured
// in one place and interpolated in another. For example:
//
//	if ($x =~ "(..)_(...)" {
//	  ... other lines of code ...
//	  $y = "\2:\1";
//	}
//
// This node type is for things like "\2:\1". They can occur quite far from the
// =~ callsite so we need to check all string literals to see if they have "\0"
// .. "\9" anywhere within them. If they do, we precompute a
// replacementCaptureMatrix which is basically compiled information about the
// replacement string -- the start/end offsets of the "\1", "\2", etc
// substrings.
type RegexCaptureReplacementNode struct {
	replacementString        string
	replacementCaptureMatrix [][]int
}

func (root *RootNode) BuildStringLiteralNode(literal string) IEvaluable {
	// The PGPG lexer produces string_literal token with surrounding quotes in the lexeme.
	// Strip them so "a" becomes a.
	if len(literal) >= 2 && literal[0] == '"' && literal[len(literal)-1] == '"' {
		literal = literal[1 : len(literal)-1]
	}
	// Convert "\t" to tab character, "\"" to double-quote character, etc.
	// This is intentionally done for StringLiteralNode but not for
	// RegexLiteralNode.  See also https://github.com/johnkerl/miller/issues/297.
	literal = lib.UnbackslashStringLiteral(literal)

	hasCaptures, replacementCaptureMatrix := lib.ReplacementHasCaptures(literal)
	if !hasCaptures {
		return &StringLiteralNode{
			literal: mlrval.FromString(literal),
		}
	} else {
		return &RegexCaptureReplacementNode{
			replacementString:        literal,
			replacementCaptureMatrix: replacementCaptureMatrix,
		}
	}
}

func (node *StringLiteralNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return node.literal
}

type BytesLiteralNode struct {
	literal *mlrval.Mlrval
}

func (root *RootNode) BuildBytesLiteralNode(literal string) IEvaluable {
	// The PGPG lexer produces a bytes_literal token with the leading 'b' and
	// surrounding quotes in the lexeme. Strip them so b"a" becomes a.
	if len(literal) >= 1 && literal[0] == 'b' {
		literal = literal[1:]
	}
	if len(literal) >= 2 && literal[0] == '"' && literal[len(literal)-1] == '"' {
		literal = literal[1 : len(literal)-1]
	}
	// UnbackslashStringLiteral is byte-oriented: "\xff" becomes the single
	// byte 0xff, not the UTF-8 encoding of U+00FF. Unlike string literals,
	// bytes literals never participate in regex-capture replacement.
	return &BytesLiteralNode{
		literal: mlrval.FromBytes([]byte(lib.UnbackslashStringLiteral(literal))),
	}
}

func (node *BytesLiteralNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return node.literal
}

// As noted above, in things like
//
//	if ($x =~ "(..)_(...)" {
//	  ... other lines of code ...
//	  $y = "\2:\1";
//	}
//
// the captures can be set (by =~ or !=~) quite far from where they are used.
// This is why we consult the state's regex captures here, to see if they've been
// set on some previous invocation of =~ or !=~.
func (node *RegexCaptureReplacementNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromString(
		lib.InterpolateCaptures(
			node.replacementString,
			node.replacementCaptureMatrix,
			state.GetRegexCaptures(),
		),
	)
}

type IntLiteralNode struct {
	literal *mlrval.Mlrval
}

// BuildIntLiteralNode handles decimal literals which are too large for 64 bits
// as floats, as is done for data fields. Only hex and octal literals can use
// all 64 bits for two's-complement negatives.
func (root *RootNode) BuildIntLiteralNode(literal string) (IEvaluable, error) {
	// A leading zero is for octal, as in 0377, unless there are digits which
	// are not octal, as in 08.
	isDecimal := !strings.HasPrefix(literal, "0") ||
		(!strings.HasPrefix(literal, "0x") && strings.ContainsAny(literal, "89"))

	if isDecimal {
		ival, err := strconv.ParseInt(literal, 10, 64)
		if err != nil {
			return root.BuildFloatLiteralNode(literal)
		}
		return &IntLiteralNode{
			literal: mlrval.FromPrevalidatedIntString(literal, ival),
		}, nil
	}

	ival, ok := lib.TryIntFromString(literal)
	if !ok {
		return nil, fmt.Errorf("mlr: number %s does not fit in 64 bits", literal)
	}
	return &IntLiteralNode{
		literal: mlrval.FromPrevalidatedIntString(literal, ival),
	}, nil
}
func (node *IntLiteralNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return node.literal
}

type FloatLiteralNode struct {
	literal *mlrval.Mlrval
}

func (root *RootNode) BuildFloatLiteralNode(literal string) (IEvaluable, error) {
	fval, ok := lib.TryFloatFromString(literal)
	if !ok {
		return nil, fmt.Errorf("mlr: number %s is out of range for a 64-bit float", literal)
	}
	return &FloatLiteralNode{
		literal: mlrval.FromPrevalidatedFloatString(literal, fval),
	}, nil
}
func (node *FloatLiteralNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return node.literal
}

type BoolLiteralNode struct {
	literal *mlrval.Mlrval
}

func (root *RootNode) BuildBoolLiteralNode(literal string) *BoolLiteralNode {
	return &BoolLiteralNode{
		literal: mlrval.FromBoolString(literal),
	}
}
func (node *BoolLiteralNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return node.literal
}

type NullLiteralNode struct {
	literal *mlrval.Mlrval
}

func (root *RootNode) BuildNullLiteralNode() *NullLiteralNode {
	return &NullLiteralNode{
		literal: mlrval.NULL,
	}
}
func (node *NullLiteralNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return node.literal
}

// Used for testing purposes; not used by the main DSL.

type MlrvalLiteralNode struct {
	literal *mlrval.Mlrval
}

func BuildMlrvalLiteralNode(literal *mlrval.Mlrval) *MlrvalLiteralNode {
	return &MlrvalLiteralNode{
		literal: literal.Copy(),
	}
}
func (node *MlrvalLiteralNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return node.literal
}

func (root *RootNode) BuildContextVariableNode(astNode *asts.ASTNode) (IEvaluable, error) {
	lib.InternalCodingErrorIf(astNode.Token == nil)
	sval := tokenLit(astNode)

	switch sval {

	case "FILENAME":
		return root.BuildFILENAMENode(), nil
	case "FILENUM":
		return root.BuildFILENUMNode(), nil

	case "NF":
		return root.BuildNFNode(), nil
	case "NR":
		return root.BuildNRNode(), nil
	case "FNR":
		return root.BuildFNRNode(), nil

	case "IRS":
		return root.BuildIRSNode(), nil
	case "IFS":
		return root.BuildIFSNode(), nil
	case "IPS":
		return root.BuildIPSNode(), nil

	case "ORS":
		return root.BuildORSNode(), nil
	case "OFS":
		return root.BuildOFSNode(), nil
	case "OPS":
		return root.BuildOPSNode(), nil
	case "FLATSEP":
		return root.BuildFLATSEPNode(), nil

	}

	return nil, fmt.Errorf("at CST BuildContextVariableNode: unhandled context variable %s", sval)
}

type FILENAMENode struct {
}

func (root *RootNode) BuildFILENAMENode() *FILENAMENode {
	return &FILENAMENode{}
}
func (node *FILENAMENode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromString(state.Context.FILENAME)
}

type FILENUMNode struct {
}

func (root *RootNode) BuildFILENUMNode() *FILENUMNode {
	return &FILENUMNode{}
}
func (node *FILENUMNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromInt(state.Context.FILENUM)
}

type NFNode struct {
}

func (root *RootNode) BuildNFNode() *NFNode {
	return &NFNode{}
}
func (node *NFNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromInt(state.Inrec.FieldCount)
}

type NRNode struct {
}

func (root *RootNode) BuildNRNode() *NRNode {
	return &NRNode{}
}
func (node *NRNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromInt(state.Context.NR)
}

type FNRNode struct {
}

func (root *RootNode) BuildFNRNode() *FNRNode {
	return &FNRNode{}
}
func (node *FNRNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromInt(state.Context.FNR)
}

type IRSNode struct {
}

func (root *RootNode) BuildIRSNode() *IRSNode {
	return &IRSNode{}
}
func (node *IRSNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromString(state.Options.ReaderOptions.IRS)
}

type IFSNode struct {
}

func (root *RootNode) BuildIFSNode() *IFSNode {
	return &IFSNode{}
}
func (node *IFSNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromString(state.Options.ReaderOptions.IFS)
}

type IPSNode struct {
}

func (root *RootNode) BuildIPSNode() *IPSNode {
	return &IPSNode{}
}
func (node *IPSNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromString(state.Options.ReaderOptions.IPS)
}

type ORSNode struct {
}

func (root *RootNode) BuildORSNode() *ORSNode {
	return &ORSNode{}
}
func (node *ORSNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromString(state.Options.WriterOptions.ORS)
}

type OFSNode struct {
}

func (root *RootNode) BuildOFSNode() *OFSNode {
	return &OFSNode{}
}
func (node *OFSNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromString(state.Options.WriterOptions.OFS)
}

type OPSNode struct {
}

func (root *RootNode) BuildOPSNode() *OPSNode {
	return &OPSNode{}
}
func (node *OPSNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromString(state.Options.WriterOptions.OPS)
}

type FLATSEPNode struct {
}

func (root *RootNode) BuildFLATSEPNode() *FLATSEPNode {
	return &FLATSEPNode{}
}
func (node *FLATSEPNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromString(state.Options.WriterOptions.FLATSEP)
}

func (root *RootNode) BuildConstantNode(astNode *asts.ASTNode) (IEvaluable, error) {
	lib.InternalCodingErrorIf(astNode.Token == nil)
	sval := tokenLit(astNode)

	switch sval {

	case "M_PI":
		return root.BuildMathPINode(), nil
	case "M_E":
		return root.BuildMathENode(), nil

	}

	return nil, fmt.Errorf("at CST BuildContextVariableNode: unhandled context variable %s", sval)
}

type MathPINode struct {
}

func (root *RootNode) BuildMathPINode() *MathPINode {
	return &MathPINode{}
}
func (node *MathPINode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromFloat(math.Pi)
}

type MathENode struct {
}

func (root *RootNode) BuildMathENode() *MathENode {
	return &MathENode{}
}
func (node *MathENode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromFloat(math.E)
}

type LiteralOneNode struct {
}

// In array slices like 'myarray[:4]', the lower index is always 1 since Miller
// user-space indices are 1-up.
func (root *RootNode) BuildArraySliceEmptyLowerIndexNode(
	astNode *asts.ASTNode,
) (*LiteralOneNode, error) {
	lib.InternalCodingErrorIf(astNode.Type != asts.NodeType(NodeTypeArraySliceEmptyLowerIndex))
	return &LiteralOneNode{}, nil
}
func (node *LiteralOneNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromInt(1)
}

type LiteralEmptyStringNode struct {
}

// In array slices like 'myarray[4:]', the upper index is always n, where n is
// the length of the array, since Miller user-space indices are 1-up. However,
// we don't have access to the array length in this AST node so we return ""
// so the slice-index CST node can compute it.
func (root *RootNode) BuildArraySliceEmptyUpperIndexNode(
	astNode *asts.ASTNode,
) (*LiteralEmptyStringNode, error) {
	lib.InternalCodingErrorIf(astNode.Type != asts.NodeType(NodeTypeArraySliceEmptyUpperIndex))
	return &LiteralEmptyStringNode{}, nil
}
func (node *LiteralEmptyStringNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	return mlrval.FromString("")
}

// The panic token is a special token which causes a panic when evaluated.
// This is for testing that AND/OR short-circuiting is implemented correctly:
// output = input1 || panic should NOT panic the process when input1 is true.

type PanicNode struct {
}

func (root *RootNode) BuildPanicNode(astNode *asts.ASTNode) (*PanicNode, error) {
	return &PanicNode{}, nil
}
func (node *PanicNode) Evaluate(
	state *runtime.State,
) *mlrval.Mlrval {
	lib.InternalCodingErrorPanic("Panic token was evaluated, not short-circuited.")
	return nil // not reached
}
