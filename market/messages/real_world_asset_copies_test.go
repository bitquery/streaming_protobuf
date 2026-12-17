package marketdata_messages_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	evm_messages "github.com/bitquery/streaming_protobuf/v2/evm/messages"
	marketdata_messages "github.com/bitquery/streaming_protobuf/v2/market/messages"
	solana_messages "github.com/bitquery/streaming_protobuf/v2/solana/messages"
)

// realWorldAssetDirs are the packages that carry RealWorldAsset, each from its own copy of one file,
// <dir>/real_world_asset.proto, so that no package imports another's. A new copy is added here.
var realWorldAssetDirs = []string{"evm", "solana", "market"}

func realWorldAssetCopies() map[string]proto.Message {
	return map[string]proto.Message{
		"evm":    &evm_messages.RealWorldAsset{},
		"solana": &solana_messages.RealWorldAsset{},
		"market": &marketdata_messages.RealWorldAsset{},
	}
}

// TestRealWorldAssetFilesAreOneText: the copies are one file, word for word but for the package line,
// comments included, so that a change made to one and not the others fails here.
func TestRealWorldAssetFilesAreOneText(t *testing.T) {
	require.Len(t, realWorldAssetCopies(), len(realWorldAssetDirs))
	var want string
	for _, dir := range realWorldAssetDirs {
		raw, err := os.ReadFile(filepath.Join("..", "..", dir, "real_world_asset.proto"))
		require.NoError(t, err)
		text := withoutPackageLine(t, raw)
		if want == "" {
			want = text
			continue
		}
		assert.Equal(t, want, text, "%s/real_world_asset.proto differs from %s's", dir, realWorldAssetDirs[0])
	}
}

func withoutPackageLine(t *testing.T, raw []byte) string {
	t.Helper()
	var kept [][]byte
	packages := 0
	for _, line := range bytes.Split(raw, []byte("\n")) {
		if bytes.HasPrefix(line, []byte("package ")) {
			packages++
			continue
		}
		kept = append(kept, line)
	}
	require.Equal(t, 1, packages, "one package line")
	return string(bytes.Join(kept, []byte("\n")))
}

type fieldShape struct {
	Name        protoreflect.Name
	Number      protoreflect.FieldNumber
	Kind        protoreflect.Kind
	Cardinality protoreflect.Cardinality
}

func shapeOf(message protoreflect.MessageDescriptor) []fieldShape {
	fields := message.Fields()
	shape := make([]fieldShape, fields.Len())
	for i := range shape {
		field := fields.Get(i)
		shape[i] = fieldShape{Name: field.Name(), Number: field.Number(), Kind: field.Kind(), Cardinality: field.Cardinality()}
	}
	return shape
}

// TestRealWorldAssetCopiesHaveOneShape: as the generated code sees them, the copies have the same
// fields - name, number, kind and cardinality - in the same order.
func TestRealWorldAssetCopiesHaveOneShape(t *testing.T) {
	want := shapeOf((&evm_messages.RealWorldAsset{}).ProtoReflect().Descriptor())
	require.NotEmpty(t, want)
	for dir, message := range realWorldAssetCopies() {
		assert.Equal(t, want, shapeOf(message.ProtoReflect().Descriptor()), dir)
	}
}

func valuesOf(message proto.Message) map[protoreflect.Name]any {
	values := map[protoreflect.Name]any{}
	message.ProtoReflect().Range(func(field protoreflect.FieldDescriptor, value protoreflect.Value) bool {
		values[field.Name()] = value.Interface()
		return true
	})
	return values
}

// TestRealWorldAssetCrossesPackages: a label one package writes reads back whole in every other, with
// no field left unknown, so a network's label is the trading node's on the wire.
func TestRealWorldAssetCrossesPackages(t *testing.T) {
	label := &evm_messages.RealWorldAsset{
		IssuerName:       "xStocks",
		IssuerAddress:    "0x696c685a02a1fc6e2aacbe26cd6695f4f4a6a085",
		TickerSymbol:     "AAPL",
		TickerName:       "Apple Inc.",
		TickerSource:     "registry",
		IssuerAssetId:    "0x" + string(bytes.Repeat([]byte("ab"), 32)),
		TermsUrl:         "https://example.com/terms",
		Form:             "bridged",
		OriginalNetwork:  "bid:eth",
		OriginalAddress:  "0x0000000000000000000000000000000000000001",
		Multiplier:       1.0083,
		ControlLeftBlock: 23_000_001,
		ControlHolder:    "0x0000000000000000000000000000000000000002",
	}
	want := valuesOf(label)
	require.Len(t, want, label.ProtoReflect().Descriptor().Fields().Len(), "every field of the label is set")

	raw, err := proto.Marshal(label)
	require.NoError(t, err)
	for dir, message := range realWorldAssetCopies() {
		read := message.ProtoReflect().New().Interface()
		require.NoError(t, proto.Unmarshal(raw, read), dir)
		assert.Equal(t, want, valuesOf(read), dir)
		assert.Empty(t, read.ProtoReflect().GetUnknown(), dir)
	}
}

// TestRealWorldAssetKeepsTheIsinNumbers: every copy keeps 6 and 7, and the names Isin and IsinSource,
// reserved, so no other field takes them and the ISIN can come back under them.
func TestRealWorldAssetKeepsTheIsinNumbers(t *testing.T) {
	for dir, message := range realWorldAssetCopies() {
		descriptor := message.ProtoReflect().Descriptor()
		for _, number := range []protoreflect.FieldNumber{6, 7} {
			assert.True(t, descriptor.ReservedRanges().Has(number), "%s: %d is reserved", dir, number)
		}
		for _, name := range []protoreflect.Name{"Isin", "IsinSource"} {
			assert.True(t, descriptor.ReservedNames().Has(name), "%s: %s is reserved", dir, name)
		}
	}
}
