// Auto-generated to Go types and interfaces using snowpc 0.0.4 (https://github.com/foks-proj/go-snowpack-compiler)
//  Input file:../../proto-src/lcl/vault.snowp

package lcl

import (
	"context"
	"errors"
	"github.com/foks-proj/go-snowpack-rpc/rpc"
	"time"
)

import lib "github.com/foks-proj/go-foks/proto/lib"

type VaultTarget struct {
	Actor     lib.FQUser
	Workspace lib.PartyID
}
type VaultTargetInternal__ struct {
	_struct   struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Actor     *lib.FQUserInternal__
	Workspace *lib.PartyIDInternal__
}

func (v VaultTargetInternal__) Import() VaultTarget {
	return VaultTarget{
		Actor: (func(x *lib.FQUserInternal__) (ret lib.FQUser) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Actor),
		Workspace: (func(x *lib.PartyIDInternal__) (ret lib.PartyID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Workspace),
	}
}
func (v VaultTarget) Export() *VaultTargetInternal__ {
	return &VaultTargetInternal__{
		Actor:     v.Actor.Export(),
		Workspace: v.Workspace.Export(),
	}
}
func (v *VaultTarget) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultTarget) Decode(dec rpc.Decoder) error {
	var tmp VaultTargetInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v *VaultTarget) Bytes() []byte { return nil }

type VaultUnlockChallenge struct {
	Target  VaultTarget
	Nonce   lib.VaultID
	Expires lib.Time
}
type VaultUnlockChallengeInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target  *VaultTargetInternal__
	Nonce   *lib.VaultIDInternal__
	Expires *lib.TimeInternal__
}

func (v VaultUnlockChallengeInternal__) Import() VaultUnlockChallenge {
	return VaultUnlockChallenge{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Target),
		Nonce: (func(x *lib.VaultIDInternal__) (ret lib.VaultID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Nonce),
		Expires: (func(x *lib.TimeInternal__) (ret lib.Time) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Expires),
	}
}
func (v VaultUnlockChallenge) Export() *VaultUnlockChallengeInternal__ {
	return &VaultUnlockChallengeInternal__{
		Target:  v.Target.Export(),
		Nonce:   v.Nonce.Export(),
		Expires: v.Expires.Export(),
	}
}
func (v *VaultUnlockChallenge) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultUnlockChallenge) Decode(dec rpc.Decoder) error {
	var tmp VaultUnlockChallengeInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

var VaultUnlockChallengeTypeUniqueID = rpc.TypeUniqueID(0x85fb2039d1dce33d)

func (v *VaultUnlockChallenge) GetTypeUniqueID() rpc.TypeUniqueID {
	return VaultUnlockChallengeTypeUniqueID
}
func (v *VaultUnlockChallenge) Bytes() []byte { return nil }

type VaultGrantReview struct {
	Target       VaultTarget
	Head         lib.StdHash
	OwnerKey     lib.EntityID
	Rule         lib.VaultRule
	RecipientKey lib.EntityID
}
type VaultGrantReviewInternal__ struct {
	_struct      struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target       *VaultTargetInternal__
	Head         *lib.StdHashInternal__
	OwnerKey     *lib.EntityIDInternal__
	Rule         *lib.VaultRuleInternal__
	RecipientKey *lib.EntityIDInternal__
}

func (v VaultGrantReviewInternal__) Import() VaultGrantReview {
	return VaultGrantReview{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Target),
		Head: (func(x *lib.StdHashInternal__) (ret lib.StdHash) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Head),
		OwnerKey: (func(x *lib.EntityIDInternal__) (ret lib.EntityID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.OwnerKey),
		Rule: (func(x *lib.VaultRuleInternal__) (ret lib.VaultRule) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Rule),
		RecipientKey: (func(x *lib.EntityIDInternal__) (ret lib.EntityID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.RecipientKey),
	}
}
func (v VaultGrantReview) Export() *VaultGrantReviewInternal__ {
	return &VaultGrantReviewInternal__{
		Target:       v.Target.Export(),
		Head:         v.Head.Export(),
		OwnerKey:     v.OwnerKey.Export(),
		Rule:         v.Rule.Export(),
		RecipientKey: v.RecipientKey.Export(),
	}
}
func (v *VaultGrantReview) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultGrantReview) Decode(dec rpc.Decoder) error {
	var tmp VaultGrantReviewInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

var VaultGrantReviewTypeUniqueID = rpc.TypeUniqueID(0xc50174c25302a376)

func (v *VaultGrantReview) GetTypeUniqueID() rpc.TypeUniqueID {
	return VaultGrantReviewTypeUniqueID
}
func (v *VaultGrantReview) Bytes() []byte { return nil }

type VaultGrantPreview struct {
	Rule  lib.VaultRule
	Paths []lib.KVPath
	Token lib.StdHash
}
type VaultGrantPreviewInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Rule    *lib.VaultRuleInternal__
	Paths   *[](*lib.KVPathInternal__)
	Token   *lib.StdHashInternal__
}

func (v VaultGrantPreviewInternal__) Import() VaultGrantPreview {
	return VaultGrantPreview{
		Rule: (func(x *lib.VaultRuleInternal__) (ret lib.VaultRule) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Rule),
		Paths: (func(x *[](*lib.KVPathInternal__)) (ret []lib.KVPath) {
			if x == nil || len(*x) == 0 {
				return nil
			}
			ret = make([]lib.KVPath, len(*x))
			for k, v := range *x {
				if v == nil {
					continue
				}
				ret[k] = (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
					if x == nil {
						return ret
					}
					return x.Import()
				})(v)
			}
			return ret
		})(v.Paths),
		Token: (func(x *lib.StdHashInternal__) (ret lib.StdHash) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Token),
	}
}
func (v VaultGrantPreview) Export() *VaultGrantPreviewInternal__ {
	return &VaultGrantPreviewInternal__{
		Rule: v.Rule.Export(),
		Paths: (func(x []lib.KVPath) *[](*lib.KVPathInternal__) {
			if len(x) == 0 {
				return nil
			}
			ret := make([](*lib.KVPathInternal__), len(x))
			for k, v := range x {
				ret[k] = v.Export()
			}
			return &ret
		})(v.Paths),
		Token: v.Token.Export(),
	}
}
func (v *VaultGrantPreview) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultGrantPreview) Decode(dec rpc.Decoder) error {
	var tmp VaultGrantPreviewInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v *VaultGrantPreview) Bytes() []byte { return nil }

type VaultExportEntry struct {
	Path       lib.KVPath
	Value      lib.VaultPlaintext
	Checkpoint lib.StdHash
}
type VaultExportEntryInternal__ struct {
	_struct    struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Path       *lib.KVPathInternal__
	Value      *lib.VaultPlaintextInternal__
	Checkpoint *lib.StdHashInternal__
}

func (v VaultExportEntryInternal__) Import() VaultExportEntry {
	return VaultExportEntry{
		Path: (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Path),
		Value: (func(x *lib.VaultPlaintextInternal__) (ret lib.VaultPlaintext) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Value),
		Checkpoint: (func(x *lib.StdHashInternal__) (ret lib.StdHash) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Checkpoint),
	}
}
func (v VaultExportEntry) Export() *VaultExportEntryInternal__ {
	return &VaultExportEntryInternal__{
		Path:       v.Path.Export(),
		Value:      v.Value.Export(),
		Checkpoint: v.Checkpoint.Export(),
	}
}
func (v *VaultExportEntry) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultExportEntry) Decode(dec rpc.Decoder) error {
	var tmp VaultExportEntryInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v *VaultExportEntry) Bytes() []byte { return nil }

type VaultExportCheckpointEntry struct {
	Path       lib.KVPath
	Checkpoint lib.StdHash
}
type VaultExportCheckpointEntryInternal__ struct {
	_struct    struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Path       *lib.KVPathInternal__
	Checkpoint *lib.StdHashInternal__
}

func (v VaultExportCheckpointEntryInternal__) Import() VaultExportCheckpointEntry {
	return VaultExportCheckpointEntry{
		Path: (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Path),
		Checkpoint: (func(x *lib.StdHashInternal__) (ret lib.StdHash) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Checkpoint),
	}
}
func (v VaultExportCheckpointEntry) Export() *VaultExportCheckpointEntryInternal__ {
	return &VaultExportCheckpointEntryInternal__{
		Path:       v.Path.Export(),
		Checkpoint: v.Checkpoint.Export(),
	}
}
func (v *VaultExportCheckpointEntry) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultExportCheckpointEntry) Decode(dec rpc.Decoder) error {
	var tmp VaultExportCheckpointEntryInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v *VaultExportCheckpointEntry) Bytes() []byte { return nil }

type VaultExportCheckpoint struct {
	Folder  lib.KVPath
	Entries []VaultExportCheckpointEntry
}
type VaultExportCheckpointInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Folder  *lib.KVPathInternal__
	Entries *[](*VaultExportCheckpointEntryInternal__)
}

func (v VaultExportCheckpointInternal__) Import() VaultExportCheckpoint {
	return VaultExportCheckpoint{
		Folder: (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Folder),
		Entries: (func(x *[](*VaultExportCheckpointEntryInternal__)) (ret []VaultExportCheckpointEntry) {
			if x == nil || len(*x) == 0 {
				return nil
			}
			ret = make([]VaultExportCheckpointEntry, len(*x))
			for k, v := range *x {
				if v == nil {
					continue
				}
				ret[k] = (func(x *VaultExportCheckpointEntryInternal__) (ret VaultExportCheckpointEntry) {
					if x == nil {
						return ret
					}
					return x.Import()
				})(v)
			}
			return ret
		})(v.Entries),
	}
}
func (v VaultExportCheckpoint) Export() *VaultExportCheckpointInternal__ {
	return &VaultExportCheckpointInternal__{
		Folder: v.Folder.Export(),
		Entries: (func(x []VaultExportCheckpointEntry) *[](*VaultExportCheckpointEntryInternal__) {
			if len(x) == 0 {
				return nil
			}
			ret := make([](*VaultExportCheckpointEntryInternal__), len(x))
			for k, v := range x {
				ret[k] = v.Export()
			}
			return &ret
		})(v.Entries),
	}
}
func (v *VaultExportCheckpoint) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultExportCheckpoint) Decode(dec rpc.Decoder) error {
	var tmp VaultExportCheckpointInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

var VaultExportCheckpointTypeUniqueID = rpc.TypeUniqueID(0x40cff44884ba8ebe)

func (v *VaultExportCheckpoint) GetTypeUniqueID() rpc.TypeUniqueID {
	return VaultExportCheckpointTypeUniqueID
}
func (v *VaultExportCheckpoint) Bytes() []byte { return nil }

var VaultProtocolID rpc.ProtocolUniqueID = rpc.ProtocolUniqueID(0xa470649b)

type ClientVaultIdentityArg struct {
}
type ClientVaultIdentityArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
}

func (c ClientVaultIdentityArgInternal__) Import() ClientVaultIdentityArg {
	return ClientVaultIdentityArg{}
}
func (c ClientVaultIdentityArg) Export() *ClientVaultIdentityArgInternal__ {
	return &ClientVaultIdentityArgInternal__{}
}
func (c *ClientVaultIdentityArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultIdentityArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultIdentityArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultIdentityArg) Bytes() []byte { return nil }

type ClientVaultViewArg struct {
	Actor  lib.FQUser
	Viewer lib.PartyID
}
type ClientVaultViewArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Actor   *lib.FQUserInternal__
	Viewer  *lib.PartyIDInternal__
}

func (c ClientVaultViewArgInternal__) Import() ClientVaultViewArg {
	return ClientVaultViewArg{
		Actor: (func(x *lib.FQUserInternal__) (ret lib.FQUser) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Actor),
		Viewer: (func(x *lib.PartyIDInternal__) (ret lib.PartyID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Viewer),
	}
}
func (c ClientVaultViewArg) Export() *ClientVaultViewArgInternal__ {
	return &ClientVaultViewArgInternal__{
		Actor:  c.Actor.Export(),
		Viewer: c.Viewer.Export(),
	}
}
func (c *ClientVaultViewArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultViewArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultViewArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultViewArg) Bytes() []byte { return nil }

type ClientVaultGetArg struct {
	Target VaultTarget
	Path   lib.KVPath
}
type ClientVaultGetArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target  *VaultTargetInternal__
	Path    *lib.KVPathInternal__
}

func (c ClientVaultGetArgInternal__) Import() ClientVaultGetArg {
	return ClientVaultGetArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
		Path: (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Path),
	}
}
func (c ClientVaultGetArg) Export() *ClientVaultGetArgInternal__ {
	return &ClientVaultGetArgInternal__{
		Target: c.Target.Export(),
		Path:   c.Path.Export(),
	}
}
func (c *ClientVaultGetArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultGetArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultGetArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultGetArg) Bytes() []byte { return nil }

type ClientVaultListArg struct {
	Target VaultTarget
	Folder lib.KVPath
}
type ClientVaultListArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target  *VaultTargetInternal__
	Folder  *lib.KVPathInternal__
}

func (c ClientVaultListArgInternal__) Import() ClientVaultListArg {
	return ClientVaultListArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
		Folder: (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Folder),
	}
}
func (c ClientVaultListArg) Export() *ClientVaultListArgInternal__ {
	return &ClientVaultListArgInternal__{
		Target: c.Target.Export(),
		Folder: c.Folder.Export(),
	}
}
func (c *ClientVaultListArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultListArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultListArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultListArg) Bytes() []byte { return nil }

type ClientVaultWriteArg struct {
	Target VaultTarget
	Path   lib.KVPath
	Value  lib.VaultPlaintext
	Create bool
}
type ClientVaultWriteArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target  *VaultTargetInternal__
	Path    *lib.KVPathInternal__
	Value   *lib.VaultPlaintextInternal__
	Create  *bool
}

func (c ClientVaultWriteArgInternal__) Import() ClientVaultWriteArg {
	return ClientVaultWriteArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
		Path: (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Path),
		Value: (func(x *lib.VaultPlaintextInternal__) (ret lib.VaultPlaintext) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Value),
		Create: (func(x *bool) (ret bool) {
			if x == nil {
				return ret
			}
			return *x
		})(c.Create),
	}
}
func (c ClientVaultWriteArg) Export() *ClientVaultWriteArgInternal__ {
	return &ClientVaultWriteArgInternal__{
		Target: c.Target.Export(),
		Path:   c.Path.Export(),
		Value:  c.Value.Export(),
		Create: &c.Create,
	}
}
func (c *ClientVaultWriteArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultWriteArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultWriteArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultWriteArg) Bytes() []byte { return nil }

type ClientVaultRemoveArg struct {
	Target VaultTarget
	Path   lib.KVPath
}
type ClientVaultRemoveArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target  *VaultTargetInternal__
	Path    *lib.KVPathInternal__
}

func (c ClientVaultRemoveArgInternal__) Import() ClientVaultRemoveArg {
	return ClientVaultRemoveArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
		Path: (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Path),
	}
}
func (c ClientVaultRemoveArg) Export() *ClientVaultRemoveArgInternal__ {
	return &ClientVaultRemoveArgInternal__{
		Target: c.Target.Export(),
		Path:   c.Path.Export(),
	}
}
func (c *ClientVaultRemoveArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultRemoveArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultRemoveArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultRemoveArg) Bytes() []byte { return nil }

type ClientVaultGrantArg struct {
	Target VaultTarget
	Rule   lib.VaultRule
}
type ClientVaultGrantArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target  *VaultTargetInternal__
	Rule    *lib.VaultRuleInternal__
}

func (c ClientVaultGrantArgInternal__) Import() ClientVaultGrantArg {
	return ClientVaultGrantArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
		Rule: (func(x *lib.VaultRuleInternal__) (ret lib.VaultRule) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Rule),
	}
}
func (c ClientVaultGrantArg) Export() *ClientVaultGrantArgInternal__ {
	return &ClientVaultGrantArgInternal__{
		Target: c.Target.Export(),
		Rule:   c.Rule.Export(),
	}
}
func (c *ClientVaultGrantArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultGrantArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultGrantArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultGrantArg) Bytes() []byte { return nil }

type ClientVaultRevokeArg struct {
	Target    VaultTarget
	Recipient lib.UID
	Path      lib.KVPath
}
type ClientVaultRevokeArgInternal__ struct {
	_struct   struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target    *VaultTargetInternal__
	Recipient *lib.UIDInternal__
	Path      *lib.KVPathInternal__
}

func (c ClientVaultRevokeArgInternal__) Import() ClientVaultRevokeArg {
	return ClientVaultRevokeArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
		Recipient: (func(x *lib.UIDInternal__) (ret lib.UID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Recipient),
		Path: (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Path),
	}
}
func (c ClientVaultRevokeArg) Export() *ClientVaultRevokeArgInternal__ {
	return &ClientVaultRevokeArgInternal__{
		Target:    c.Target.Export(),
		Recipient: c.Recipient.Export(),
		Path:      c.Path.Export(),
	}
}
func (c *ClientVaultRevokeArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultRevokeArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultRevokeArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultRevokeArg) Bytes() []byte { return nil }

type ClientVaultGrantsArg struct {
	Target VaultTarget
}
type ClientVaultGrantsArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target  *VaultTargetInternal__
}

func (c ClientVaultGrantsArgInternal__) Import() ClientVaultGrantsArg {
	return ClientVaultGrantsArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
	}
}
func (c ClientVaultGrantsArg) Export() *ClientVaultGrantsArgInternal__ {
	return &ClientVaultGrantsArgInternal__{
		Target: c.Target.Export(),
	}
}
func (c *ClientVaultGrantsArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultGrantsArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultGrantsArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultGrantsArg) Bytes() []byte { return nil }

type ClientVaultRekeyArg struct {
	Target VaultTarget
}
type ClientVaultRekeyArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target  *VaultTargetInternal__
}

func (c ClientVaultRekeyArgInternal__) Import() ClientVaultRekeyArg {
	return ClientVaultRekeyArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
	}
}
func (c ClientVaultRekeyArg) Export() *ClientVaultRekeyArgInternal__ {
	return &ClientVaultRekeyArgInternal__{
		Target: c.Target.Export(),
	}
}
func (c *ClientVaultRekeyArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultRekeyArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultRekeyArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultRekeyArg) Bytes() []byte { return nil }

type ClientVaultUnlockArg struct {
	Target VaultTarget
}
type ClientVaultUnlockArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target  *VaultTargetInternal__
}

func (c ClientVaultUnlockArgInternal__) Import() ClientVaultUnlockArg {
	return ClientVaultUnlockArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
	}
}
func (c ClientVaultUnlockArg) Export() *ClientVaultUnlockArgInternal__ {
	return &ClientVaultUnlockArgInternal__{
		Target: c.Target.Export(),
	}
}
func (c *ClientVaultUnlockArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultUnlockArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultUnlockArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultUnlockArg) Bytes() []byte { return nil }

type ClientVaultLockArg struct {
	Actor lib.FQUser
}
type ClientVaultLockArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Actor   *lib.FQUserInternal__
}

func (c ClientVaultLockArgInternal__) Import() ClientVaultLockArg {
	return ClientVaultLockArg{
		Actor: (func(x *lib.FQUserInternal__) (ret lib.FQUser) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Actor),
	}
}
func (c ClientVaultLockArg) Export() *ClientVaultLockArgInternal__ {
	return &ClientVaultLockArgInternal__{
		Actor: c.Actor.Export(),
	}
}
func (c *ClientVaultLockArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultLockArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultLockArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultLockArg) Bytes() []byte { return nil }

type ClientVaultPreviewArg struct {
	Target VaultTarget
	Rule   lib.VaultRule
}
type ClientVaultPreviewArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target  *VaultTargetInternal__
	Rule    *lib.VaultRuleInternal__
}

func (c ClientVaultPreviewArgInternal__) Import() ClientVaultPreviewArg {
	return ClientVaultPreviewArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
		Rule: (func(x *lib.VaultRuleInternal__) (ret lib.VaultRule) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Rule),
	}
}
func (c ClientVaultPreviewArg) Export() *ClientVaultPreviewArgInternal__ {
	return &ClientVaultPreviewArgInternal__{
		Target: c.Target.Export(),
		Rule:   c.Rule.Export(),
	}
}
func (c *ClientVaultPreviewArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultPreviewArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultPreviewArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultPreviewArg) Bytes() []byte { return nil }

type ClientVaultApplyArg struct {
	Target   VaultTarget
	Rule     lib.VaultRule
	Expected *lib.StdHash
}
type ClientVaultApplyArgInternal__ struct {
	_struct  struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target   *VaultTargetInternal__
	Rule     *lib.VaultRuleInternal__
	Expected *lib.StdHashInternal__
}

func (c ClientVaultApplyArgInternal__) Import() ClientVaultApplyArg {
	return ClientVaultApplyArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
		Rule: (func(x *lib.VaultRuleInternal__) (ret lib.VaultRule) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Rule),
		Expected: (func(x *lib.StdHashInternal__) *lib.StdHash {
			if x == nil {
				return nil
			}
			tmp := (func(x *lib.StdHashInternal__) (ret lib.StdHash) {
				if x == nil {
					return ret
				}
				return x.Import()
			})(x)
			return &tmp
		})(c.Expected),
	}
}
func (c ClientVaultApplyArg) Export() *ClientVaultApplyArgInternal__ {
	return &ClientVaultApplyArgInternal__{
		Target: c.Target.Export(),
		Rule:   c.Rule.Export(),
		Expected: (func(x *lib.StdHash) *lib.StdHashInternal__ {
			if x == nil {
				return nil
			}
			return (*x).Export()
		})(c.Expected),
	}
}
func (c *ClientVaultApplyArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultApplyArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultApplyArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultApplyArg) Bytes() []byte { return nil }

type ClientVaultInspectArg struct {
	Target VaultTarget
}
type ClientVaultInspectArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target  *VaultTargetInternal__
}

func (c ClientVaultInspectArgInternal__) Import() ClientVaultInspectArg {
	return ClientVaultInspectArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
	}
}
func (c ClientVaultInspectArg) Export() *ClientVaultInspectArgInternal__ {
	return &ClientVaultInspectArgInternal__{
		Target: c.Target.Export(),
	}
}
func (c *ClientVaultInspectArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultInspectArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultInspectArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultInspectArg) Bytes() []byte { return nil }

type ClientVaultCheckpointArg struct {
	Target VaultTarget
	Path   lib.KVPath
}
type ClientVaultCheckpointArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target  *VaultTargetInternal__
	Path    *lib.KVPathInternal__
}

func (c ClientVaultCheckpointArgInternal__) Import() ClientVaultCheckpointArg {
	return ClientVaultCheckpointArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
		Path: (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Path),
	}
}
func (c ClientVaultCheckpointArg) Export() *ClientVaultCheckpointArgInternal__ {
	return &ClientVaultCheckpointArgInternal__{
		Target: c.Target.Export(),
		Path:   c.Path.Export(),
	}
}
func (c *ClientVaultCheckpointArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultCheckpointArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultCheckpointArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultCheckpointArg) Bytes() []byte { return nil }

type ClientVaultGetAtArg struct {
	Target     VaultTarget
	Path       lib.KVPath
	Checkpoint lib.StdHash
}
type ClientVaultGetAtArgInternal__ struct {
	_struct    struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target     *VaultTargetInternal__
	Path       *lib.KVPathInternal__
	Checkpoint *lib.StdHashInternal__
}

func (c ClientVaultGetAtArgInternal__) Import() ClientVaultGetAtArg {
	return ClientVaultGetAtArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
		Path: (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Path),
		Checkpoint: (func(x *lib.StdHashInternal__) (ret lib.StdHash) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Checkpoint),
	}
}
func (c ClientVaultGetAtArg) Export() *ClientVaultGetAtArgInternal__ {
	return &ClientVaultGetAtArgInternal__{
		Target:     c.Target.Export(),
		Path:       c.Path.Export(),
		Checkpoint: c.Checkpoint.Export(),
	}
}
func (c *ClientVaultGetAtArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultGetAtArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultGetAtArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultGetAtArg) Bytes() []byte { return nil }

type ClientVaultExportArg struct {
	Target VaultTarget
	Folder lib.KVPath
}
type ClientVaultExportArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target  *VaultTargetInternal__
	Folder  *lib.KVPathInternal__
}

func (c ClientVaultExportArgInternal__) Import() ClientVaultExportArg {
	return ClientVaultExportArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
		Folder: (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Folder),
	}
}
func (c ClientVaultExportArg) Export() *ClientVaultExportArgInternal__ {
	return &ClientVaultExportArgInternal__{
		Target: c.Target.Export(),
		Folder: c.Folder.Export(),
	}
}
func (c *ClientVaultExportArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultExportArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultExportArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultExportArg) Bytes() []byte { return nil }

type ClientVaultExportAtArg struct {
	Target     VaultTarget
	Folder     lib.KVPath
	Checkpoint lib.StdHash
}
type ClientVaultExportAtArgInternal__ struct {
	_struct    struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target     *VaultTargetInternal__
	Folder     *lib.KVPathInternal__
	Checkpoint *lib.StdHashInternal__
}

func (c ClientVaultExportAtArgInternal__) Import() ClientVaultExportAtArg {
	return ClientVaultExportAtArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
		Folder: (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Folder),
		Checkpoint: (func(x *lib.StdHashInternal__) (ret lib.StdHash) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Checkpoint),
	}
}
func (c ClientVaultExportAtArg) Export() *ClientVaultExportAtArgInternal__ {
	return &ClientVaultExportAtArgInternal__{
		Target:     c.Target.Export(),
		Folder:     c.Folder.Export(),
		Checkpoint: c.Checkpoint.Export(),
	}
}
func (c *ClientVaultExportAtArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultExportAtArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultExportAtArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultExportAtArg) Bytes() []byte { return nil }

type ClientVaultExportCheckpointArg struct {
	Target VaultTarget
	Folder lib.KVPath
}
type ClientVaultExportCheckpointArgInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Target  *VaultTargetInternal__
	Folder  *lib.KVPathInternal__
}

func (c ClientVaultExportCheckpointArgInternal__) Import() ClientVaultExportCheckpointArg {
	return ClientVaultExportCheckpointArg{
		Target: (func(x *VaultTargetInternal__) (ret VaultTarget) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Target),
		Folder: (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(c.Folder),
	}
}
func (c ClientVaultExportCheckpointArg) Export() *ClientVaultExportCheckpointArgInternal__ {
	return &ClientVaultExportCheckpointArgInternal__{
		Target: c.Target.Export(),
		Folder: c.Folder.Export(),
	}
}
func (c *ClientVaultExportCheckpointArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(c.Export())
}

func (c *ClientVaultExportCheckpointArg) Decode(dec rpc.Decoder) error {
	var tmp ClientVaultExportCheckpointArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*c = tmp.Import()
	return nil
}

func (c *ClientVaultExportCheckpointArg) Bytes() []byte { return nil }

type VaultInterface interface {
	ClientVaultIdentity(context.Context) (lib.FQUser, error)
	ClientVaultView(context.Context, ClientVaultViewArg) error
	ClientVaultGet(context.Context, ClientVaultGetArg) (lib.VaultPlaintext, error)
	ClientVaultList(context.Context, ClientVaultListArg) ([]lib.KVPath, error)
	ClientVaultWrite(context.Context, ClientVaultWriteArg) error
	ClientVaultRemove(context.Context, ClientVaultRemoveArg) error
	ClientVaultGrant(context.Context, ClientVaultGrantArg) error
	ClientVaultRevoke(context.Context, ClientVaultRevokeArg) error
	ClientVaultGrants(context.Context, VaultTarget) ([]lib.VaultRule, error)
	ClientVaultRekey(context.Context, VaultTarget) error
	ClientVaultUnlock(context.Context, VaultTarget) (lib.Time, error)
	ClientVaultLock(context.Context, lib.FQUser) error
	ClientVaultPreview(context.Context, ClientVaultPreviewArg) (VaultGrantPreview, error)
	ClientVaultApply(context.Context, ClientVaultApplyArg) error
	ClientVaultInspect(context.Context, VaultTarget) ([]lib.VaultRule, error)
	ClientVaultCheckpoint(context.Context, ClientVaultCheckpointArg) (lib.StdHash, error)
	ClientVaultGetAt(context.Context, ClientVaultGetAtArg) (lib.VaultPlaintext, error)
	ClientVaultExport(context.Context, ClientVaultExportArg) ([]VaultExportEntry, error)
	ClientVaultExportAt(context.Context, ClientVaultExportAtArg) ([]VaultExportEntry, error)
	ClientVaultExportCheckpoint(context.Context, ClientVaultExportCheckpointArg) (lib.StdHash, error)
	ErrorWrapper() func(error) lib.Status
	CheckArgHeader(ctx context.Context, h Header) error
	MakeResHeader() Header
}

func VaultMakeGenericErrorWrapper(f VaultErrorWrapper) rpc.WrapErrorFunc {
	return func(err error) interface{} {
		if err == nil {
			return err
		}
		return f(err).Export()
	}
}

type VaultErrorUnwrapper func(lib.Status) error
type VaultErrorWrapper func(error) lib.Status

type vaultErrorUnwrapperAdapter struct {
	h VaultErrorUnwrapper
}

func (v vaultErrorUnwrapperAdapter) MakeArg() interface{} {
	return &lib.StatusInternal__{}
}

func (v vaultErrorUnwrapperAdapter) UnwrapError(raw interface{}) (appError error, dispatchError error) {
	sTmp, ok := raw.(*lib.StatusInternal__)
	if !ok {
		return nil, errors.New("error converting to internal type in UnwrapError")
	}
	if sTmp == nil {
		return nil, nil
	}
	return v.h(sTmp.Import()), nil
}

var _ rpc.ErrorUnwrapper = vaultErrorUnwrapperAdapter{}

type VaultClient struct {
	Cli            rpc.GenericClient
	ErrorUnwrapper VaultErrorUnwrapper
	MakeArgHeader  func() Header
	CheckResHeader func(context.Context, Header) error
}

func (c VaultClient) ClientVaultIdentity(ctx context.Context) (res lib.FQUser, err error) {
	var arg ClientVaultIdentityArg
	warg := &rpc.DataWrap[Header, *ClientVaultIdentityArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, lib.FQUserInternal__]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 0, "Vault.clientVaultIdentity"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	res = tmp.Data.Import()
	return
}
func (c VaultClient) ClientVaultView(ctx context.Context, arg ClientVaultViewArg) (err error) {
	warg := &rpc.DataWrap[Header, *ClientVaultViewArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, interface{}]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 1, "Vault.clientVaultView"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	return
}
func (c VaultClient) ClientVaultGet(ctx context.Context, arg ClientVaultGetArg) (res lib.VaultPlaintext, err error) {
	warg := &rpc.DataWrap[Header, *ClientVaultGetArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, lib.VaultPlaintextInternal__]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 2, "Vault.clientVaultGet"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	res = tmp.Data.Import()
	return
}
func (c VaultClient) ClientVaultList(ctx context.Context, arg ClientVaultListArg) (res []lib.KVPath, err error) {
	warg := &rpc.DataWrap[Header, *ClientVaultListArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, [](*lib.KVPathInternal__)]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 3, "Vault.clientVaultList"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	res = (func(x *[](*lib.KVPathInternal__)) (ret []lib.KVPath) {
		if x == nil || len(*x) == 0 {
			return nil
		}
		ret = make([]lib.KVPath, len(*x))
		for k, v := range *x {
			if v == nil {
				continue
			}
			ret[k] = (func(x *lib.KVPathInternal__) (ret lib.KVPath) {
				if x == nil {
					return ret
				}
				return x.Import()
			})(v)
		}
		return ret
	})(&tmp.Data)
	return
}
func (c VaultClient) ClientVaultWrite(ctx context.Context, arg ClientVaultWriteArg) (err error) {
	warg := &rpc.DataWrap[Header, *ClientVaultWriteArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, interface{}]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 4, "Vault.clientVaultWrite"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	return
}
func (c VaultClient) ClientVaultRemove(ctx context.Context, arg ClientVaultRemoveArg) (err error) {
	warg := &rpc.DataWrap[Header, *ClientVaultRemoveArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, interface{}]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 5, "Vault.clientVaultRemove"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	return
}
func (c VaultClient) ClientVaultGrant(ctx context.Context, arg ClientVaultGrantArg) (err error) {
	warg := &rpc.DataWrap[Header, *ClientVaultGrantArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, interface{}]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 6, "Vault.clientVaultGrant"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	return
}
func (c VaultClient) ClientVaultRevoke(ctx context.Context, arg ClientVaultRevokeArg) (err error) {
	warg := &rpc.DataWrap[Header, *ClientVaultRevokeArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, interface{}]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 7, "Vault.clientVaultRevoke"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	return
}
func (c VaultClient) ClientVaultGrants(ctx context.Context, target VaultTarget) (res []lib.VaultRule, err error) {
	arg := ClientVaultGrantsArg{
		Target: target,
	}
	warg := &rpc.DataWrap[Header, *ClientVaultGrantsArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, [](*lib.VaultRuleInternal__)]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 8, "Vault.clientVaultGrants"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	res = (func(x *[](*lib.VaultRuleInternal__)) (ret []lib.VaultRule) {
		if x == nil || len(*x) == 0 {
			return nil
		}
		ret = make([]lib.VaultRule, len(*x))
		for k, v := range *x {
			if v == nil {
				continue
			}
			ret[k] = (func(x *lib.VaultRuleInternal__) (ret lib.VaultRule) {
				if x == nil {
					return ret
				}
				return x.Import()
			})(v)
		}
		return ret
	})(&tmp.Data)
	return
}
func (c VaultClient) ClientVaultRekey(ctx context.Context, target VaultTarget) (err error) {
	arg := ClientVaultRekeyArg{
		Target: target,
	}
	warg := &rpc.DataWrap[Header, *ClientVaultRekeyArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, interface{}]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 9, "Vault.clientVaultRekey"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	return
}
func (c VaultClient) ClientVaultUnlock(ctx context.Context, target VaultTarget) (res lib.Time, err error) {
	arg := ClientVaultUnlockArg{
		Target: target,
	}
	warg := &rpc.DataWrap[Header, *ClientVaultUnlockArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, lib.TimeInternal__]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 10, "Vault.clientVaultUnlock"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	res = tmp.Data.Import()
	return
}
func (c VaultClient) ClientVaultLock(ctx context.Context, actor lib.FQUser) (err error) {
	arg := ClientVaultLockArg{
		Actor: actor,
	}
	warg := &rpc.DataWrap[Header, *ClientVaultLockArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, interface{}]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 11, "Vault.clientVaultLock"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	return
}
func (c VaultClient) ClientVaultPreview(ctx context.Context, arg ClientVaultPreviewArg) (res VaultGrantPreview, err error) {
	warg := &rpc.DataWrap[Header, *ClientVaultPreviewArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, VaultGrantPreviewInternal__]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 12, "Vault.clientVaultPreview"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	res = tmp.Data.Import()
	return
}
func (c VaultClient) ClientVaultApply(ctx context.Context, arg ClientVaultApplyArg) (err error) {
	warg := &rpc.DataWrap[Header, *ClientVaultApplyArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, interface{}]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 13, "Vault.clientVaultApply"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	return
}
func (c VaultClient) ClientVaultInspect(ctx context.Context, target VaultTarget) (res []lib.VaultRule, err error) {
	arg := ClientVaultInspectArg{
		Target: target,
	}
	warg := &rpc.DataWrap[Header, *ClientVaultInspectArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, [](*lib.VaultRuleInternal__)]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 14, "Vault.clientVaultInspect"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	res = (func(x *[](*lib.VaultRuleInternal__)) (ret []lib.VaultRule) {
		if x == nil || len(*x) == 0 {
			return nil
		}
		ret = make([]lib.VaultRule, len(*x))
		for k, v := range *x {
			if v == nil {
				continue
			}
			ret[k] = (func(x *lib.VaultRuleInternal__) (ret lib.VaultRule) {
				if x == nil {
					return ret
				}
				return x.Import()
			})(v)
		}
		return ret
	})(&tmp.Data)
	return
}
func (c VaultClient) ClientVaultCheckpoint(ctx context.Context, arg ClientVaultCheckpointArg) (res lib.StdHash, err error) {
	warg := &rpc.DataWrap[Header, *ClientVaultCheckpointArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, lib.StdHashInternal__]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 15, "Vault.clientVaultCheckpoint"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	res = tmp.Data.Import()
	return
}
func (c VaultClient) ClientVaultGetAt(ctx context.Context, arg ClientVaultGetAtArg) (res lib.VaultPlaintext, err error) {
	warg := &rpc.DataWrap[Header, *ClientVaultGetAtArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, lib.VaultPlaintextInternal__]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 16, "Vault.clientVaultGetAt"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	res = tmp.Data.Import()
	return
}
func (c VaultClient) ClientVaultExport(ctx context.Context, arg ClientVaultExportArg) (res []VaultExportEntry, err error) {
	warg := &rpc.DataWrap[Header, *ClientVaultExportArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, [](*VaultExportEntryInternal__)]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 17, "Vault.clientVaultExport"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	res = (func(x *[](*VaultExportEntryInternal__)) (ret []VaultExportEntry) {
		if x == nil || len(*x) == 0 {
			return nil
		}
		ret = make([]VaultExportEntry, len(*x))
		for k, v := range *x {
			if v == nil {
				continue
			}
			ret[k] = (func(x *VaultExportEntryInternal__) (ret VaultExportEntry) {
				if x == nil {
					return ret
				}
				return x.Import()
			})(v)
		}
		return ret
	})(&tmp.Data)
	return
}
func (c VaultClient) ClientVaultExportAt(ctx context.Context, arg ClientVaultExportAtArg) (res []VaultExportEntry, err error) {
	warg := &rpc.DataWrap[Header, *ClientVaultExportAtArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, [](*VaultExportEntryInternal__)]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 18, "Vault.clientVaultExportAt"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	res = (func(x *[](*VaultExportEntryInternal__)) (ret []VaultExportEntry) {
		if x == nil || len(*x) == 0 {
			return nil
		}
		ret = make([]VaultExportEntry, len(*x))
		for k, v := range *x {
			if v == nil {
				continue
			}
			ret[k] = (func(x *VaultExportEntryInternal__) (ret VaultExportEntry) {
				if x == nil {
					return ret
				}
				return x.Import()
			})(v)
		}
		return ret
	})(&tmp.Data)
	return
}
func (c VaultClient) ClientVaultExportCheckpoint(ctx context.Context, arg ClientVaultExportCheckpointArg) (res lib.StdHash, err error) {
	warg := &rpc.DataWrap[Header, *ClientVaultExportCheckpointArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[Header, lib.StdHashInternal__]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 19, "Vault.clientVaultExportCheckpoint"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	res = tmp.Data.Import()
	return
}
func VaultProtocol(i VaultInterface) rpc.ProtocolV2 {
	return rpc.ProtocolV2{
		Name: "Vault",
		ID:   VaultProtocolID,
		Methods: map[rpc.Position]rpc.ServeHandlerDescriptionV2{
			0: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultIdentityArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultIdentityArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultIdentityArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						tmp, err := i.ClientVaultIdentity(ctx)
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, *lib.FQUserInternal__]{
							Data:   tmp.Export(),
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultIdentity",
			},
			1: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultViewArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultViewArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultViewArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						err := i.ClientVaultView(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, interface{}]{
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultView",
			},
			2: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultGetArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultGetArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultGetArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						tmp, err := i.ClientVaultGet(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, *lib.VaultPlaintextInternal__]{
							Data:   tmp.Export(),
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultGet",
			},
			3: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultListArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultListArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultListArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						tmp, err := i.ClientVaultList(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						lst := (func(x []lib.KVPath) *[](*lib.KVPathInternal__) {
							if len(x) == 0 {
								return nil
							}
							ret := make([](*lib.KVPathInternal__), len(x))
							for k, v := range x {
								ret[k] = v.Export()
							}
							return &ret
						})(tmp)
						ret := rpc.DataWrap[Header, [](*lib.KVPathInternal__)]{
							Header: i.MakeResHeader(),
						}
						if lst != nil {
							ret.Data = *lst
						}
						return &ret, nil
					},
				},
				Name: "clientVaultList",
			},
			4: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultWriteArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultWriteArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultWriteArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						err := i.ClientVaultWrite(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, interface{}]{
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultWrite",
			},
			5: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultRemoveArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultRemoveArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultRemoveArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						err := i.ClientVaultRemove(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, interface{}]{
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultRemove",
			},
			6: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultGrantArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultGrantArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultGrantArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						err := i.ClientVaultGrant(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, interface{}]{
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultGrant",
			},
			7: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultRevokeArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultRevokeArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultRevokeArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						err := i.ClientVaultRevoke(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, interface{}]{
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultRevoke",
			},
			8: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultGrantsArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultGrantsArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultGrantsArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						tmp, err := i.ClientVaultGrants(ctx, (typedArg.Import()).Target)
						if err != nil {
							return nil, err
						}
						lst := (func(x []lib.VaultRule) *[](*lib.VaultRuleInternal__) {
							if len(x) == 0 {
								return nil
							}
							ret := make([](*lib.VaultRuleInternal__), len(x))
							for k, v := range x {
								ret[k] = v.Export()
							}
							return &ret
						})(tmp)
						ret := rpc.DataWrap[Header, [](*lib.VaultRuleInternal__)]{
							Header: i.MakeResHeader(),
						}
						if lst != nil {
							ret.Data = *lst
						}
						return &ret, nil
					},
				},
				Name: "clientVaultGrants",
			},
			9: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultRekeyArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultRekeyArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultRekeyArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						err := i.ClientVaultRekey(ctx, (typedArg.Import()).Target)
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, interface{}]{
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultRekey",
			},
			10: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultUnlockArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultUnlockArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultUnlockArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						tmp, err := i.ClientVaultUnlock(ctx, (typedArg.Import()).Target)
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, *lib.TimeInternal__]{
							Data:   tmp.Export(),
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultUnlock",
			},
			11: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultLockArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultLockArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultLockArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						err := i.ClientVaultLock(ctx, (typedArg.Import()).Actor)
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, interface{}]{
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultLock",
			},
			12: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultPreviewArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultPreviewArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultPreviewArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						tmp, err := i.ClientVaultPreview(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, *VaultGrantPreviewInternal__]{
							Data:   tmp.Export(),
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultPreview",
			},
			13: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultApplyArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultApplyArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultApplyArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						err := i.ClientVaultApply(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, interface{}]{
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultApply",
			},
			14: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultInspectArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultInspectArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultInspectArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						tmp, err := i.ClientVaultInspect(ctx, (typedArg.Import()).Target)
						if err != nil {
							return nil, err
						}
						lst := (func(x []lib.VaultRule) *[](*lib.VaultRuleInternal__) {
							if len(x) == 0 {
								return nil
							}
							ret := make([](*lib.VaultRuleInternal__), len(x))
							for k, v := range x {
								ret[k] = v.Export()
							}
							return &ret
						})(tmp)
						ret := rpc.DataWrap[Header, [](*lib.VaultRuleInternal__)]{
							Header: i.MakeResHeader(),
						}
						if lst != nil {
							ret.Data = *lst
						}
						return &ret, nil
					},
				},
				Name: "clientVaultInspect",
			},
			15: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultCheckpointArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultCheckpointArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultCheckpointArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						tmp, err := i.ClientVaultCheckpoint(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, *lib.StdHashInternal__]{
							Data:   tmp.Export(),
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultCheckpoint",
			},
			16: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultGetAtArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultGetAtArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultGetAtArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						tmp, err := i.ClientVaultGetAt(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, *lib.VaultPlaintextInternal__]{
							Data:   tmp.Export(),
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultGetAt",
			},
			17: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultExportArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultExportArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultExportArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						tmp, err := i.ClientVaultExport(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						lst := (func(x []VaultExportEntry) *[](*VaultExportEntryInternal__) {
							if len(x) == 0 {
								return nil
							}
							ret := make([](*VaultExportEntryInternal__), len(x))
							for k, v := range x {
								ret[k] = v.Export()
							}
							return &ret
						})(tmp)
						ret := rpc.DataWrap[Header, [](*VaultExportEntryInternal__)]{
							Header: i.MakeResHeader(),
						}
						if lst != nil {
							ret.Data = *lst
						}
						return &ret, nil
					},
				},
				Name: "clientVaultExport",
			},
			18: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultExportAtArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultExportAtArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultExportAtArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						tmp, err := i.ClientVaultExportAt(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						lst := (func(x []VaultExportEntry) *[](*VaultExportEntryInternal__) {
							if len(x) == 0 {
								return nil
							}
							ret := make([](*VaultExportEntryInternal__), len(x))
							for k, v := range x {
								ret[k] = v.Export()
							}
							return &ret
						})(tmp)
						ret := rpc.DataWrap[Header, [](*VaultExportEntryInternal__)]{
							Header: i.MakeResHeader(),
						}
						if lst != nil {
							ret.Data = *lst
						}
						return &ret, nil
					},
				},
				Name: "clientVaultExportAt",
			},
			19: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[Header, *ClientVaultExportCheckpointArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[Header, *ClientVaultExportCheckpointArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[Header, *ClientVaultExportCheckpointArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						tmp, err := i.ClientVaultExportCheckpoint(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[Header, *lib.StdHashInternal__]{
							Data:   tmp.Export(),
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "clientVaultExportCheckpoint",
			},
		},
		WrapError: VaultMakeGenericErrorWrapper(i.ErrorWrapper()),
	}
}

func init() {
	rpc.AddUnique(VaultUnlockChallengeTypeUniqueID)
	rpc.AddUnique(VaultGrantReviewTypeUniqueID)
	rpc.AddUnique(VaultExportCheckpointTypeUniqueID)
	rpc.AddUnique(VaultProtocolID)
}
