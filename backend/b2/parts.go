package b2

import "context"

// AcceptedParts describes a finished large file: the size of each part and
// the SHA1 of every part as B2 accepted it, in part order.
type AcceptedParts struct {
	Remote    string
	Size      int64
	ChunkSize int64
	SHA1s     []string
}

type acceptedPartsKey struct{}

// WithAcceptedParts returns a context whose large uploads report their
// accepted part SHA1s to fn once B2 has finished the file.
//
// The SHA1s are computed from the bytes actually sent and verified by B2,
// so comparing them with a fresh read of the source proves the stored
// object matches the source.
func WithAcceptedParts(ctx context.Context, fn func(AcceptedParts)) context.Context {
	return context.WithValue(ctx, acceptedPartsKey{}, fn)
}

func reportAcceptedParts(ctx context.Context, up *largeUpload) {
	fn, ok := ctx.Value(acceptedPartsKey{}).(func(AcceptedParts))
	if !ok || up.doCopy {
		return
	}
	sha1s := make([]string, len(up.sha1s))
	copy(sha1s, up.sha1s)
	fn(AcceptedParts{Remote: up.o.remote, Size: up.size, ChunkSize: up.chunkSize, SHA1s: sha1s})
}
