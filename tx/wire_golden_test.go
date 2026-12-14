package tx_test

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/celestiaorg/go-square/v4/share"
	"github.com/celestiaorg/go-square/v4/tx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The tests in this file pin the protobuf bytes that google.golang.org/protobuf
// writes for BlobTx, IndexWrapper, and BlobProto. These bytes are part of
// blocks, so a dependency update must not change them. The expected bytes come
// from the protobuf encoding rules in proto/blob/v4/blob.proto, not from the
// library. Do not change them to make a dependency bump pass.

// goldenNamespace is a v0 namespace: 18 zero bytes then 10 bytes of 0x0a.
var goldenNamespace = share.MustNewV0Namespace(bytes.Repeat([]byte{0x0a}, share.NamespaceVersionZeroIDSize))

// goldenNamespaceIDHex is the 28 byte namespace ID of goldenNamespace.
var goldenNamespaceIDHex = strings.Repeat("00", 18) + strings.Repeat("0a", 10)

// goldenV0BlobHex is a BlobProto with data "hi" and share version 0.
// share_version, namespace_version, and signer are zero, so they are not
// written.
var goldenV0BlobHex = "0a1c" + goldenNamespaceIDHex + // namespace_id
	"12026869" // data = "hi"

func TestBlobMarshalGolden(t *testing.T) {
	t.Run("share version 0", func(t *testing.T) {
		blob, err := share.NewV0Blob(goldenNamespace, []byte("hi"))
		require.NoError(t, err)
		got, err := blob.Marshal()
		require.NoError(t, err)
		assert.Equal(t, goldenV0BlobHex, hex.EncodeToString(got))
	})
	t.Run("share version 1 with signer", func(t *testing.T) {
		signer := bytes.Repeat([]byte{0x01}, share.SignerSize)
		blob, err := share.NewV1Blob(goldenNamespace, []byte("hi"), signer)
		require.NoError(t, err)
		got, err := blob.Marshal()
		require.NoError(t, err)
		want := "0a1c" + goldenNamespaceIDHex + // namespace_id
			"12026869" + // data = "hi"
			"1801" + // share_version = 1
			"2a14" + strings.Repeat("01", share.SignerSize) // signer
		assert.Equal(t, want, hex.EncodeToString(got))

		decoded, err := share.UnmarshalBlob(got)
		require.NoError(t, err)
		assert.Equal(t, blob, decoded)
	})
}

func TestMarshalBlobTxGolden(t *testing.T) {
	blob, err := share.NewV0Blob(goldenNamespace, []byte("hi"))
	require.NoError(t, err)

	got, err := tx.MarshalBlobTx([]byte("tx"), blob)
	require.NoError(t, err)

	want := "0a027478" + // tx = "tx"
		"1222" + goldenV0BlobHex + // blobs[0], 34 bytes
		"1a04424c4f42" // type_id = "BLOB"
	assert.Equal(t, want, hex.EncodeToString(got))

	wire, err := hex.DecodeString(want)
	require.NoError(t, err)
	for name, unmarshal := range map[string]func([]byte) (*tx.BlobTx, bool, error){
		"UnmarshalBlobTx":       tx.UnmarshalBlobTx,
		"UnmarshalBlobTxNoCopy": tx.UnmarshalBlobTxNoCopy,
	} {
		t.Run(name, func(t *testing.T) {
			decoded, isBlobTx, err := unmarshal(wire)
			require.NoError(t, err)
			require.True(t, isBlobTx)
			assert.Equal(t, []byte("tx"), decoded.Tx)
			require.Len(t, decoded.Blobs, 1)
			assert.Equal(t, blob, decoded.Blobs[0])
		})
	}
}

func TestMarshalIndexWrapperGolden(t *testing.T) {
	got, err := tx.MarshalIndexWrapper([]byte("tx"), 5, 300)
	require.NoError(t, err)

	want := "0a027478" + // tx = "tx"
		"120305ac02" + // share_indexes = [5, 300], packed
		"1a04494e4458" // type_id = "INDX"
	assert.Equal(t, want, hex.EncodeToString(got))

	wire, err := hex.DecodeString(want)
	require.NoError(t, err)
	decoded, isIndexWrapper := tx.UnmarshalIndexWrapper(wire)
	require.True(t, isIndexWrapper)
	assert.Equal(t, []byte("tx"), decoded.Tx)
	assert.Equal(t, []uint32{5, 300}, decoded.ShareIndexes)
}
