package lib

import "math"

// Versions must fit the signed integers in the client and server databases.
func (h *VaultHead) AssertNormalized() error {
	if h == nil || h.Workspace.Host.IsZero() || h.Revision == 0 || h.Revision > math.MaxInt64 ||
		h.DirectoryHash.IsZero() || !h.OwnerGen.IsValid() || h.OwnerGen > math.MaxInt32 {
		return DataError("invalid vault head")
	}
	return h.Workspace.Party.Check()
}

func (v *VaultValue) AssertNormalized() error {
	if v == nil || v.HeadHash.IsZero() || v.Resource == (VaultID{}) || v.Version == 0 || v.Version > math.MaxInt64 {
		return DataError("invalid vault value")
	}
	return v.Writer.Check()
}
