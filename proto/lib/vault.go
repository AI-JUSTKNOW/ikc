// Auto-generated to Go types and interfaces using snowpc 0.0.4 (https://github.com/foks-proj/go-snowpack-compiler)
//  Input file:../../proto-src/lib/vault.snowp

package lib

import (
	"errors"
	"fmt"
	"github.com/foks-proj/go-snowpack-rpc/rpc"
)

type VaultID [16]byte
type VaultIDInternal__ [16]byte

func (v VaultID) Export() *VaultIDInternal__ {
	tmp := (([16]byte)(v))
	return ((*VaultIDInternal__)(&tmp))
}
func (v VaultIDInternal__) Import() VaultID {
	tmp := ([16]byte)(v)
	return VaultID((func(x *[16]byte) (ret [16]byte) {
		if x == nil {
			return ret
		}
		return *x
	})(&tmp))
}

func (v *VaultID) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultID) Decode(dec rpc.Decoder) error {
	var tmp VaultIDInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v VaultID) Bytes() []byte {
	return (v)[:]
}

type VaultPlaintext []byte
type VaultPlaintextInternal__ []byte

func (v VaultPlaintext) Export() *VaultPlaintextInternal__ {
	tmp := (([]byte)(v))
	return ((*VaultPlaintextInternal__)(&tmp))
}
func (v VaultPlaintextInternal__) Import() VaultPlaintext {
	tmp := ([]byte)(v)
	return VaultPlaintext((func(x *[]byte) (ret []byte) {
		if x == nil {
			return ret
		}
		return *x
	})(&tmp))
}

func (v *VaultPlaintext) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultPlaintext) Decode(dec rpc.Decoder) error {
	var tmp VaultPlaintextInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

var VaultPlaintextTypeUniqueID = rpc.TypeUniqueID(0xb6a273c2a8aaf00c)

func (v *VaultPlaintext) GetTypeUniqueID() rpc.TypeUniqueID {
	return VaultPlaintextTypeUniqueID
}
func (v VaultPlaintext) Bytes() []byte {
	return (v)[:]
}

type VaultKeyPayload struct {
	Workspace FQParty
	Revision  KVVersion
	Resource  VaultID
	Recipient PartyID
	Path      KVPath
	Seed      SecretSeed32
	PathHash  StdHash
}
type VaultKeyPayloadInternal__ struct {
	_struct   struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Workspace *FQPartyInternal__
	Revision  *KVVersionInternal__
	Resource  *VaultIDInternal__
	Recipient *PartyIDInternal__
	Path      *KVPathInternal__
	Seed      *SecretSeed32Internal__
	PathHash  *StdHashInternal__
}

func (v VaultKeyPayloadInternal__) Import() VaultKeyPayload {
	return VaultKeyPayload{
		Workspace: (func(x *FQPartyInternal__) (ret FQParty) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Workspace),
		Revision: (func(x *KVVersionInternal__) (ret KVVersion) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Revision),
		Resource: (func(x *VaultIDInternal__) (ret VaultID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Resource),
		Recipient: (func(x *PartyIDInternal__) (ret PartyID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Recipient),
		Path: (func(x *KVPathInternal__) (ret KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Path),
		Seed: (func(x *SecretSeed32Internal__) (ret SecretSeed32) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Seed),
		PathHash: (func(x *StdHashInternal__) (ret StdHash) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.PathHash),
	}
}
func (v VaultKeyPayload) Export() *VaultKeyPayloadInternal__ {
	return &VaultKeyPayloadInternal__{
		Workspace: v.Workspace.Export(),
		Revision:  v.Revision.Export(),
		Resource:  v.Resource.Export(),
		Recipient: v.Recipient.Export(),
		Path:      v.Path.Export(),
		Seed:      v.Seed.Export(),
		PathHash:  v.PathHash.Export(),
	}
}
func (v *VaultKeyPayload) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultKeyPayload) Decode(dec rpc.Decoder) error {
	var tmp VaultKeyPayloadInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

var VaultKeyPayloadTypeUniqueID = rpc.TypeUniqueID(0x84c8eabee2e928b1)

func (v *VaultKeyPayload) GetTypeUniqueID() rpc.TypeUniqueID {
	return VaultKeyPayloadTypeUniqueID
}
func (v *VaultKeyPayload) Bytes() []byte { return nil }

type VaultNamePayload struct {
	Workspace FQParty
	Revision  KVVersion
	Resource  VaultID
	Recipient PartyID
	Path      KVPath
}
type VaultNamePayloadInternal__ struct {
	_struct   struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Workspace *FQPartyInternal__
	Revision  *KVVersionInternal__
	Resource  *VaultIDInternal__
	Recipient *PartyIDInternal__
	Path      *KVPathInternal__
}

func (v VaultNamePayloadInternal__) Import() VaultNamePayload {
	return VaultNamePayload{
		Workspace: (func(x *FQPartyInternal__) (ret FQParty) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Workspace),
		Revision: (func(x *KVVersionInternal__) (ret KVVersion) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Revision),
		Resource: (func(x *VaultIDInternal__) (ret VaultID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Resource),
		Recipient: (func(x *PartyIDInternal__) (ret PartyID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Recipient),
		Path: (func(x *KVPathInternal__) (ret KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Path),
	}
}
func (v VaultNamePayload) Export() *VaultNamePayloadInternal__ {
	return &VaultNamePayloadInternal__{
		Workspace: v.Workspace.Export(),
		Revision:  v.Revision.Export(),
		Resource:  v.Resource.Export(),
		Recipient: v.Recipient.Export(),
		Path:      v.Path.Export(),
	}
}
func (v *VaultNamePayload) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultNamePayload) Decode(dec rpc.Decoder) error {
	var tmp VaultNamePayloadInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

var VaultNamePayloadTypeUniqueID = rpc.TypeUniqueID(0x8b45a337d45c82e9)

func (v *VaultNamePayload) GetTypeUniqueID() rpc.TypeUniqueID {
	return VaultNamePayloadTypeUniqueID
}
func (v *VaultNamePayload) Bytes() []byte { return nil }

type VaultBoxType int

const (
	VaultBoxType_HYBRID    VaultBoxType = 2
	VaultBoxType_NAME      VaultBoxType = 3
	VaultBoxType_POLICY_V2 VaultBoxType = 4
)

var VaultBoxTypeMap = map[string]VaultBoxType{
	"HYBRID":    2,
	"NAME":      3,
	"POLICY_V2": 4,
}
var VaultBoxTypeRevMap = map[VaultBoxType]string{
	2: "HYBRID",
	3: "NAME",
	4: "POLICY_V2",
}

type VaultBoxTypeInternal__ VaultBoxType

func (v VaultBoxTypeInternal__) Import() VaultBoxType {
	return VaultBoxType(v)
}
func (v VaultBoxType) Export() *VaultBoxTypeInternal__ {
	return ((*VaultBoxTypeInternal__)(&v))
}

type VaultBox struct {
	T     VaultBoxType
	F_2__ *BoxHybrid `json:"f2,omitempty"`
	F_3__ *BoxHybrid `json:"f3,omitempty"`
	F_4__ *BoxHybrid `json:"f4,omitempty"`
}
type VaultBoxInternal__ struct {
	_struct  struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	T        VaultBoxType
	Switch__ VaultBoxInternalSwitch__
}
type VaultBoxInternalSwitch__ struct {
	_struct struct{}             `codec:",omitempty"` //lint:ignore U1000 msgpack internal field
	F_2__   *BoxHybridInternal__ `codec:"2"`
	F_3__   *BoxHybridInternal__ `codec:"3"`
	F_4__   *BoxHybridInternal__ `codec:"4"`
}

func (v VaultBox) GetT() (ret VaultBoxType, err error) {
	switch v.T {
	case VaultBoxType_HYBRID:
		if v.F_2__ == nil {
			return ret, errors.New("unexpected nil case for F_2__")
		}
	case VaultBoxType_NAME:
		if v.F_3__ == nil {
			return ret, errors.New("unexpected nil case for F_3__")
		}
	case VaultBoxType_POLICY_V2:
		if v.F_4__ == nil {
			return ret, errors.New("unexpected nil case for F_4__")
		}
	}
	return v.T, nil
}
func (v VaultBox) Hybrid() BoxHybrid {
	if v.F_2__ == nil {
		panic("unexpected nil case; should have been checked")
	}
	if v.T != VaultBoxType_HYBRID {
		panic(fmt.Sprintf("unexpected switch value (%v) when Hybrid is called", v.T))
	}
	return *v.F_2__
}
func (v VaultBox) Name() BoxHybrid {
	if v.F_3__ == nil {
		panic("unexpected nil case; should have been checked")
	}
	if v.T != VaultBoxType_NAME {
		panic(fmt.Sprintf("unexpected switch value (%v) when Name is called", v.T))
	}
	return *v.F_3__
}
func (v VaultBox) PolicyV2() BoxHybrid {
	if v.F_4__ == nil {
		panic("unexpected nil case; should have been checked")
	}
	if v.T != VaultBoxType_POLICY_V2 {
		panic(fmt.Sprintf("unexpected switch value (%v) when PolicyV2 is called", v.T))
	}
	return *v.F_4__
}
func NewVaultBoxWithHybrid(v BoxHybrid) VaultBox {
	return VaultBox{
		T:     VaultBoxType_HYBRID,
		F_2__: &v,
	}
}
func NewVaultBoxWithName(v BoxHybrid) VaultBox {
	return VaultBox{
		T:     VaultBoxType_NAME,
		F_3__: &v,
	}
}
func NewVaultBoxWithPolicyV2(v BoxHybrid) VaultBox {
	return VaultBox{
		T:     VaultBoxType_POLICY_V2,
		F_4__: &v,
	}
}
func (v VaultBoxInternal__) Import() VaultBox {
	return VaultBox{
		T: v.T,
		F_2__: (func(x *BoxHybridInternal__) *BoxHybrid {
			if x == nil {
				return nil
			}
			tmp := (func(x *BoxHybridInternal__) (ret BoxHybrid) {
				if x == nil {
					return ret
				}
				return x.Import()
			})(x)
			return &tmp
		})(v.Switch__.F_2__),
		F_3__: (func(x *BoxHybridInternal__) *BoxHybrid {
			if x == nil {
				return nil
			}
			tmp := (func(x *BoxHybridInternal__) (ret BoxHybrid) {
				if x == nil {
					return ret
				}
				return x.Import()
			})(x)
			return &tmp
		})(v.Switch__.F_3__),
		F_4__: (func(x *BoxHybridInternal__) *BoxHybrid {
			if x == nil {
				return nil
			}
			tmp := (func(x *BoxHybridInternal__) (ret BoxHybrid) {
				if x == nil {
					return ret
				}
				return x.Import()
			})(x)
			return &tmp
		})(v.Switch__.F_4__),
	}
}
func (v VaultBox) Export() *VaultBoxInternal__ {
	return &VaultBoxInternal__{
		T: v.T,
		Switch__: VaultBoxInternalSwitch__{
			F_2__: (func(x *BoxHybrid) *BoxHybridInternal__ {
				if x == nil {
					return nil
				}
				return (*x).Export()
			})(v.F_2__),
			F_3__: (func(x *BoxHybrid) *BoxHybridInternal__ {
				if x == nil {
					return nil
				}
				return (*x).Export()
			})(v.F_3__),
			F_4__: (func(x *BoxHybrid) *BoxHybridInternal__ {
				if x == nil {
					return nil
				}
				return (*x).Export()
			})(v.F_4__),
		},
	}
}
func (v *VaultBox) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultBox) Decode(dec rpc.Decoder) error {
	var tmp VaultBoxInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v *VaultBox) Bytes() []byte { return nil }

type VaultShare struct {
	Recipient  PartyID
	VerifyKey  EntityID
	List       bool
	Update     bool
	Expires    Time
	KeyBox     VaultBox
	Membership Seqno
}
type VaultShareInternal__ struct {
	_struct    struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Recipient  *PartyIDInternal__
	VerifyKey  *EntityIDInternal__
	List       *bool
	Update     *bool
	Expires    *TimeInternal__
	KeyBox     *VaultBoxInternal__
	Membership *SeqnoInternal__
}

func (v VaultShareInternal__) Import() VaultShare {
	return VaultShare{
		Recipient: (func(x *PartyIDInternal__) (ret PartyID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Recipient),
		VerifyKey: (func(x *EntityIDInternal__) (ret EntityID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.VerifyKey),
		List: (func(x *bool) (ret bool) {
			if x == nil {
				return ret
			}
			return *x
		})(v.List),
		Update: (func(x *bool) (ret bool) {
			if x == nil {
				return ret
			}
			return *x
		})(v.Update),
		Expires: (func(x *TimeInternal__) (ret Time) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Expires),
		KeyBox: (func(x *VaultBoxInternal__) (ret VaultBox) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.KeyBox),
		Membership: (func(x *SeqnoInternal__) (ret Seqno) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Membership),
	}
}
func (v VaultShare) Export() *VaultShareInternal__ {
	return &VaultShareInternal__{
		Recipient:  v.Recipient.Export(),
		VerifyKey:  v.VerifyKey.Export(),
		List:       &v.List,
		Update:     &v.Update,
		Expires:    v.Expires.Export(),
		KeyBox:     v.KeyBox.Export(),
		Membership: v.Membership.Export(),
	}
}
func (v *VaultShare) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultShare) Decode(dec rpc.Decoder) error {
	var tmp VaultShareInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v *VaultShare) Bytes() []byte { return nil }

type VaultEntry struct {
	Resource VaultID
	Shares   []VaultShare
}
type VaultEntryInternal__ struct {
	_struct  struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Resource *VaultIDInternal__
	Shares   *[](*VaultShareInternal__)
}

func (v VaultEntryInternal__) Import() VaultEntry {
	return VaultEntry{
		Resource: (func(x *VaultIDInternal__) (ret VaultID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Resource),
		Shares: (func(x *[](*VaultShareInternal__)) (ret []VaultShare) {
			if x == nil || len(*x) == 0 {
				return nil
			}
			ret = make([]VaultShare, len(*x))
			for k, v := range *x {
				if v == nil {
					continue
				}
				ret[k] = (func(x *VaultShareInternal__) (ret VaultShare) {
					if x == nil {
						return ret
					}
					return x.Import()
				})(v)
			}
			return ret
		})(v.Shares),
	}
}
func (v VaultEntry) Export() *VaultEntryInternal__ {
	return &VaultEntryInternal__{
		Resource: v.Resource.Export(),
		Shares: (func(x []VaultShare) *[](*VaultShareInternal__) {
			if len(x) == 0 {
				return nil
			}
			ret := make([](*VaultShareInternal__), len(x))
			for k, v := range x {
				ret[k] = v.Export()
			}
			return &ret
		})(v.Shares),
	}
}
func (v *VaultEntry) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultEntry) Decode(dec rpc.Decoder) error {
	var tmp VaultEntryInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v *VaultEntry) Bytes() []byte { return nil }

type VaultRule struct {
	Recipient  FQUser
	Path       KVPath
	Folder     bool
	List       bool
	Update     bool
	Expires    Time
	Membership Seqno
	ListOnly   bool
}
type VaultRuleInternal__ struct {
	_struct    struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Recipient  *FQUserInternal__
	Path       *KVPathInternal__
	Folder     *bool
	List       *bool
	Update     *bool
	Expires    *TimeInternal__
	Membership *SeqnoInternal__
	ListOnly   *bool
}

func (v VaultRuleInternal__) Import() VaultRule {
	return VaultRule{
		Recipient: (func(x *FQUserInternal__) (ret FQUser) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Recipient),
		Path: (func(x *KVPathInternal__) (ret KVPath) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Path),
		Folder: (func(x *bool) (ret bool) {
			if x == nil {
				return ret
			}
			return *x
		})(v.Folder),
		List: (func(x *bool) (ret bool) {
			if x == nil {
				return ret
			}
			return *x
		})(v.List),
		Update: (func(x *bool) (ret bool) {
			if x == nil {
				return ret
			}
			return *x
		})(v.Update),
		Expires: (func(x *TimeInternal__) (ret Time) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Expires),
		Membership: (func(x *SeqnoInternal__) (ret Seqno) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Membership),
		ListOnly: (func(x *bool) (ret bool) {
			if x == nil {
				return ret
			}
			return *x
		})(v.ListOnly),
	}
}
func (v VaultRule) Export() *VaultRuleInternal__ {
	return &VaultRuleInternal__{
		Recipient:  v.Recipient.Export(),
		Path:       v.Path.Export(),
		Folder:     &v.Folder,
		List:       &v.List,
		Update:     &v.Update,
		Expires:    v.Expires.Export(),
		Membership: v.Membership.Export(),
		ListOnly:   &v.ListOnly,
	}
}
func (v *VaultRule) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultRule) Decode(dec rpc.Decoder) error {
	var tmp VaultRuleInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v *VaultRule) Bytes() []byte { return nil }

type VaultPolicy struct {
	Workspace FQParty
	Revision  KVVersion
	Rules     []VaultRule
}
type VaultPolicyInternal__ struct {
	_struct   struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Workspace *FQPartyInternal__
	Revision  *KVVersionInternal__
	Rules     *[](*VaultRuleInternal__)
}

func (v VaultPolicyInternal__) Import() VaultPolicy {
	return VaultPolicy{
		Workspace: (func(x *FQPartyInternal__) (ret FQParty) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Workspace),
		Revision: (func(x *KVVersionInternal__) (ret KVVersion) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Revision),
		Rules: (func(x *[](*VaultRuleInternal__)) (ret []VaultRule) {
			if x == nil || len(*x) == 0 {
				return nil
			}
			ret = make([]VaultRule, len(*x))
			for k, v := range *x {
				if v == nil {
					continue
				}
				ret[k] = (func(x *VaultRuleInternal__) (ret VaultRule) {
					if x == nil {
						return ret
					}
					return x.Import()
				})(v)
			}
			return ret
		})(v.Rules),
	}
}
func (v VaultPolicy) Export() *VaultPolicyInternal__ {
	return &VaultPolicyInternal__{
		Workspace: v.Workspace.Export(),
		Revision:  v.Revision.Export(),
		Rules: (func(x []VaultRule) *[](*VaultRuleInternal__) {
			if len(x) == 0 {
				return nil
			}
			ret := make([](*VaultRuleInternal__), len(x))
			for k, v := range x {
				ret[k] = v.Export()
			}
			return &ret
		})(v.Rules),
	}
}
func (v *VaultPolicy) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultPolicy) Decode(dec rpc.Decoder) error {
	var tmp VaultPolicyInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

var VaultPolicyTypeUniqueID = rpc.TypeUniqueID(0xdc80845dfb012594)

func (v *VaultPolicy) GetTypeUniqueID() rpc.TypeUniqueID {
	return VaultPolicyTypeUniqueID
}
func (v *VaultPolicy) Bytes() []byte { return nil }

type VaultDirectory struct {
	Entries   []VaultEntry
	PolicyBox VaultBox
}
type VaultDirectoryInternal__ struct {
	_struct   struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Entries   *[](*VaultEntryInternal__)
	PolicyBox *VaultBoxInternal__
}

func (v VaultDirectoryInternal__) Import() VaultDirectory {
	return VaultDirectory{
		Entries: (func(x *[](*VaultEntryInternal__)) (ret []VaultEntry) {
			if x == nil || len(*x) == 0 {
				return nil
			}
			ret = make([]VaultEntry, len(*x))
			for k, v := range *x {
				if v == nil {
					continue
				}
				ret[k] = (func(x *VaultEntryInternal__) (ret VaultEntry) {
					if x == nil {
						return ret
					}
					return x.Import()
				})(v)
			}
			return ret
		})(v.Entries),
		PolicyBox: (func(x *VaultBoxInternal__) (ret VaultBox) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.PolicyBox),
	}
}
func (v VaultDirectory) Export() *VaultDirectoryInternal__ {
	return &VaultDirectoryInternal__{
		Entries: (func(x []VaultEntry) *[](*VaultEntryInternal__) {
			if len(x) == 0 {
				return nil
			}
			ret := make([](*VaultEntryInternal__), len(x))
			for k, v := range x {
				ret[k] = v.Export()
			}
			return &ret
		})(v.Entries),
		PolicyBox: v.PolicyBox.Export(),
	}
}
func (v *VaultDirectory) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultDirectory) Decode(dec rpc.Decoder) error {
	var tmp VaultDirectoryInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

var VaultDirectoryTypeUniqueID = rpc.TypeUniqueID(0xaaffcdbc5479023e)

func (v *VaultDirectory) GetTypeUniqueID() rpc.TypeUniqueID {
	return VaultDirectoryTypeUniqueID
}
func (v *VaultDirectory) Bytes() []byte { return nil }

type VaultHead struct {
	Workspace     FQParty
	Revision      KVVersion
	DirectoryHash StdHash
	OwnerGen      Generation
}
type VaultHeadInternal__ struct {
	_struct       struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Workspace     *FQPartyInternal__
	Revision      *KVVersionInternal__
	DirectoryHash *StdHashInternal__
	OwnerGen      *GenerationInternal__
}

func (v VaultHeadInternal__) Import() VaultHead {
	return VaultHead{
		Workspace: (func(x *FQPartyInternal__) (ret FQParty) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Workspace),
		Revision: (func(x *KVVersionInternal__) (ret KVVersion) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Revision),
		DirectoryHash: (func(x *StdHashInternal__) (ret StdHash) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.DirectoryHash),
		OwnerGen: (func(x *GenerationInternal__) (ret Generation) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.OwnerGen),
	}
}
func (v VaultHead) Export() *VaultHeadInternal__ {
	return &VaultHeadInternal__{
		Workspace:     v.Workspace.Export(),
		Revision:      v.Revision.Export(),
		DirectoryHash: v.DirectoryHash.Export(),
		OwnerGen:      v.OwnerGen.Export(),
	}
}
func (v *VaultHead) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultHead) Decode(dec rpc.Decoder) error {
	var tmp VaultHeadInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

var VaultHeadTypeUniqueID = rpc.TypeUniqueID(0x808e2f5b35474f18)

func (v *VaultHead) GetTypeUniqueID() rpc.TypeUniqueID {
	return VaultHeadTypeUniqueID
}
func (v *VaultHead) Bytes() []byte { return nil }

type VaultManifest struct {
	Head      VaultHead
	Sig       Signature
	Directory *VaultDirectory
}
type VaultManifestInternal__ struct {
	_struct   struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Head      *VaultHeadInternal__
	Sig       *SignatureInternal__
	Directory *VaultDirectoryInternal__
}

func (v VaultManifestInternal__) Import() VaultManifest {
	return VaultManifest{
		Head: (func(x *VaultHeadInternal__) (ret VaultHead) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Head),
		Sig: (func(x *SignatureInternal__) (ret Signature) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Sig),
		Directory: (func(x *VaultDirectoryInternal__) *VaultDirectory {
			if x == nil {
				return nil
			}
			tmp := (func(x *VaultDirectoryInternal__) (ret VaultDirectory) {
				if x == nil {
					return ret
				}
				return x.Import()
			})(x)
			return &tmp
		})(v.Directory),
	}
}
func (v VaultManifest) Export() *VaultManifestInternal__ {
	return &VaultManifestInternal__{
		Head: v.Head.Export(),
		Sig:  v.Sig.Export(),
		Directory: (func(x *VaultDirectory) *VaultDirectoryInternal__ {
			if x == nil {
				return nil
			}
			return (*x).Export()
		})(v.Directory),
	}
}
func (v *VaultManifest) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultManifest) Decode(dec rpc.Decoder) error {
	var tmp VaultManifestInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v *VaultManifest) Bytes() []byte { return nil }

type VaultValue struct {
	HeadHash StdHash
	Resource VaultID
	Version  KVVersion
	Writer   PartyID
	Data     SecretBox
}
type VaultValueInternal__ struct {
	_struct  struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	HeadHash *StdHashInternal__
	Resource *VaultIDInternal__
	Version  *KVVersionInternal__
	Writer   *PartyIDInternal__
	Data     *SecretBoxInternal__
}

func (v VaultValueInternal__) Import() VaultValue {
	return VaultValue{
		HeadHash: (func(x *StdHashInternal__) (ret StdHash) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.HeadHash),
		Resource: (func(x *VaultIDInternal__) (ret VaultID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Resource),
		Version: (func(x *KVVersionInternal__) (ret KVVersion) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Version),
		Writer: (func(x *PartyIDInternal__) (ret PartyID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Writer),
		Data: (func(x *SecretBoxInternal__) (ret SecretBox) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Data),
	}
}
func (v VaultValue) Export() *VaultValueInternal__ {
	return &VaultValueInternal__{
		HeadHash: v.HeadHash.Export(),
		Resource: v.Resource.Export(),
		Version:  v.Version.Export(),
		Writer:   v.Writer.Export(),
		Data:     v.Data.Export(),
	}
}
func (v *VaultValue) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultValue) Decode(dec rpc.Decoder) error {
	var tmp VaultValueInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

var VaultValueTypeUniqueID = rpc.TypeUniqueID(0xc6b83c36e7f76892)

func (v *VaultValue) GetTypeUniqueID() rpc.TypeUniqueID {
	return VaultValueTypeUniqueID
}
func (v *VaultValue) Bytes() []byte { return nil }

type SignedVaultValue struct {
	Value VaultValue
	Sig   Signature
}
type SignedVaultValueInternal__ struct {
	_struct struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Value   *VaultValueInternal__
	Sig     *SignatureInternal__
}

func (s SignedVaultValueInternal__) Import() SignedVaultValue {
	return SignedVaultValue{
		Value: (func(x *VaultValueInternal__) (ret VaultValue) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(s.Value),
		Sig: (func(x *SignatureInternal__) (ret Signature) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(s.Sig),
	}
}
func (s SignedVaultValue) Export() *SignedVaultValueInternal__ {
	return &SignedVaultValueInternal__{
		Value: s.Value.Export(),
		Sig:   s.Sig.Export(),
	}
}
func (s *SignedVaultValue) Encode(enc rpc.Encoder) error {
	return enc.Encode(s.Export())
}

func (s *SignedVaultValue) Decode(dec rpc.Decoder) error {
	var tmp SignedVaultValueInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*s = tmp.Import()
	return nil
}

func (s *SignedVaultValue) Bytes() []byte { return nil }

type VaultSnapshot struct {
	Manifest VaultManifest
	Values   []SignedVaultValue
}
type VaultSnapshotInternal__ struct {
	_struct  struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Manifest *VaultManifestInternal__
	Values   *[](*SignedVaultValueInternal__)
}

func (v VaultSnapshotInternal__) Import() VaultSnapshot {
	return VaultSnapshot{
		Manifest: (func(x *VaultManifestInternal__) (ret VaultManifest) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Manifest),
		Values: (func(x *[](*SignedVaultValueInternal__)) (ret []SignedVaultValue) {
			if x == nil || len(*x) == 0 {
				return nil
			}
			ret = make([]SignedVaultValue, len(*x))
			for k, v := range *x {
				if v == nil {
					continue
				}
				ret[k] = (func(x *SignedVaultValueInternal__) (ret SignedVaultValue) {
					if x == nil {
						return ret
					}
					return x.Import()
				})(v)
			}
			return ret
		})(v.Values),
	}
}
func (v VaultSnapshot) Export() *VaultSnapshotInternal__ {
	return &VaultSnapshotInternal__{
		Manifest: v.Manifest.Export(),
		Values: (func(x []SignedVaultValue) *[](*SignedVaultValueInternal__) {
			if len(x) == 0 {
				return nil
			}
			ret := make([](*SignedVaultValueInternal__), len(x))
			for k, v := range x {
				ret[k] = v.Export()
			}
			return &ret
		})(v.Values),
	}
}
func (v *VaultSnapshot) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultSnapshot) Decode(dec rpc.Decoder) error {
	var tmp VaultSnapshotInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

var VaultSnapshotTypeUniqueID = rpc.TypeUniqueID(0xfc1e4eadf1d693fb)

func (v *VaultSnapshot) GetTypeUniqueID() rpc.TypeUniqueID {
	return VaultSnapshotTypeUniqueID
}
func (v *VaultSnapshot) Bytes() []byte { return nil }

func init() {
	rpc.AddUnique(VaultPlaintextTypeUniqueID)
	rpc.AddUnique(VaultKeyPayloadTypeUniqueID)
	rpc.AddUnique(VaultNamePayloadTypeUniqueID)
	rpc.AddUnique(VaultPolicyTypeUniqueID)
	rpc.AddUnique(VaultDirectoryTypeUniqueID)
	rpc.AddUnique(VaultHeadTypeUniqueID)
	rpc.AddUnique(VaultValueTypeUniqueID)
	rpc.AddUnique(VaultSnapshotTypeUniqueID)
}
