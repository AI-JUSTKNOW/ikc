// Auto-generated to Go types and interfaces using snowpc 0.0.4 (https://github.com/foks-proj/go-snowpack-compiler)
//  Input file:../../proto-src/rem/vault.snowp

package rem

import (
	"context"
	"errors"
	"github.com/foks-proj/go-snowpack-rpc/rpc"
	"time"
)

import lib "github.com/foks-proj/go-foks/proto/lib"

var VaultProtocolID rpc.ProtocolUniqueID = rpc.ProtocolUniqueID(0xaf4f96fd)

type VaultDescribeArg struct {
	Auth      KVAuth
	Workspace lib.FQParty
}
type VaultDescribeArgInternal__ struct {
	_struct   struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Auth      *KVAuthInternal__
	Workspace *lib.FQPartyInternal__
}

func (v VaultDescribeArgInternal__) Import() VaultDescribeArg {
	return VaultDescribeArg{
		Auth: (func(x *KVAuthInternal__) (ret KVAuth) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Auth),
		Workspace: (func(x *lib.FQPartyInternal__) (ret lib.FQParty) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Workspace),
	}
}
func (v VaultDescribeArg) Export() *VaultDescribeArgInternal__ {
	return &VaultDescribeArgInternal__{
		Auth:      v.Auth.Export(),
		Workspace: v.Workspace.Export(),
	}
}
func (v *VaultDescribeArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultDescribeArg) Decode(dec rpc.Decoder) error {
	var tmp VaultDescribeArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v *VaultDescribeArg) Bytes() []byte { return nil }

type VaultGetArg struct {
	Auth      KVAuth
	Workspace lib.FQParty
	HeadHash  lib.StdHash
	Resource  lib.VaultID
}
type VaultGetArgInternal__ struct {
	_struct   struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Auth      *KVAuthInternal__
	Workspace *lib.FQPartyInternal__
	HeadHash  *lib.StdHashInternal__
	Resource  *lib.VaultIDInternal__
}

func (v VaultGetArgInternal__) Import() VaultGetArg {
	return VaultGetArg{
		Auth: (func(x *KVAuthInternal__) (ret KVAuth) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Auth),
		Workspace: (func(x *lib.FQPartyInternal__) (ret lib.FQParty) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Workspace),
		HeadHash: (func(x *lib.StdHashInternal__) (ret lib.StdHash) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.HeadHash),
		Resource: (func(x *lib.VaultIDInternal__) (ret lib.VaultID) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Resource),
	}
}
func (v VaultGetArg) Export() *VaultGetArgInternal__ {
	return &VaultGetArgInternal__{
		Auth:      v.Auth.Export(),
		Workspace: v.Workspace.Export(),
		HeadHash:  v.HeadHash.Export(),
		Resource:  v.Resource.Export(),
	}
}
func (v *VaultGetArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultGetArg) Decode(dec rpc.Decoder) error {
	var tmp VaultGetArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v *VaultGetArg) Bytes() []byte { return nil }

type VaultUpdateArg struct {
	Auth      KVAuth
	Workspace lib.FQParty
	Next      lib.SignedVaultValue
}
type VaultUpdateArgInternal__ struct {
	_struct   struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Auth      *KVAuthInternal__
	Workspace *lib.FQPartyInternal__
	Next      *lib.SignedVaultValueInternal__
}

func (v VaultUpdateArgInternal__) Import() VaultUpdateArg {
	return VaultUpdateArg{
		Auth: (func(x *KVAuthInternal__) (ret KVAuth) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Auth),
		Workspace: (func(x *lib.FQPartyInternal__) (ret lib.FQParty) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Workspace),
		Next: (func(x *lib.SignedVaultValueInternal__) (ret lib.SignedVaultValue) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Next),
	}
}
func (v VaultUpdateArg) Export() *VaultUpdateArgInternal__ {
	return &VaultUpdateArgInternal__{
		Auth:      v.Auth.Export(),
		Workspace: v.Workspace.Export(),
		Next:      v.Next.Export(),
	}
}
func (v *VaultUpdateArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultUpdateArg) Decode(dec rpc.Decoder) error {
	var tmp VaultUpdateArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v *VaultUpdateArg) Bytes() []byte { return nil }

type VaultPublishArg struct {
	Auth     KVAuth
	Expected lib.StdHash
	Snapshot lib.VaultSnapshot
}
type VaultPublishArgInternal__ struct {
	_struct  struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Auth     *KVAuthInternal__
	Expected *lib.StdHashInternal__
	Snapshot *lib.VaultSnapshotInternal__
}

func (v VaultPublishArgInternal__) Import() VaultPublishArg {
	return VaultPublishArg{
		Auth: (func(x *KVAuthInternal__) (ret KVAuth) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Auth),
		Expected: (func(x *lib.StdHashInternal__) (ret lib.StdHash) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Expected),
		Snapshot: (func(x *lib.VaultSnapshotInternal__) (ret lib.VaultSnapshot) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Snapshot),
	}
}
func (v VaultPublishArg) Export() *VaultPublishArgInternal__ {
	return &VaultPublishArgInternal__{
		Auth:     v.Auth.Export(),
		Expected: v.Expected.Export(),
		Snapshot: v.Snapshot.Export(),
	}
}
func (v *VaultPublishArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultPublishArg) Decode(dec rpc.Decoder) error {
	var tmp VaultPublishArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v *VaultPublishArg) Bytes() []byte { return nil }

type VaultExportArg struct {
	Auth      KVAuth
	Workspace lib.FQParty
	HeadHash  lib.StdHash
	Resources []lib.VaultID
}
type VaultExportArgInternal__ struct {
	_struct   struct{} `codec:",toarray"` //lint:ignore U1000 msgpack internal field
	Auth      *KVAuthInternal__
	Workspace *lib.FQPartyInternal__
	HeadHash  *lib.StdHashInternal__
	Resources *[](*lib.VaultIDInternal__)
}

func (v VaultExportArgInternal__) Import() VaultExportArg {
	return VaultExportArg{
		Auth: (func(x *KVAuthInternal__) (ret KVAuth) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Auth),
		Workspace: (func(x *lib.FQPartyInternal__) (ret lib.FQParty) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.Workspace),
		HeadHash: (func(x *lib.StdHashInternal__) (ret lib.StdHash) {
			if x == nil {
				return ret
			}
			return x.Import()
		})(v.HeadHash),
		Resources: (func(x *[](*lib.VaultIDInternal__)) (ret []lib.VaultID) {
			if x == nil || len(*x) == 0 {
				return nil
			}
			ret = make([]lib.VaultID, len(*x))
			for k, v := range *x {
				if v == nil {
					continue
				}
				ret[k] = (func(x *lib.VaultIDInternal__) (ret lib.VaultID) {
					if x == nil {
						return ret
					}
					return x.Import()
				})(v)
			}
			return ret
		})(v.Resources),
	}
}
func (v VaultExportArg) Export() *VaultExportArgInternal__ {
	return &VaultExportArgInternal__{
		Auth:      v.Auth.Export(),
		Workspace: v.Workspace.Export(),
		HeadHash:  v.HeadHash.Export(),
		Resources: (func(x []lib.VaultID) *[](*lib.VaultIDInternal__) {
			if len(x) == 0 {
				return nil
			}
			ret := make([](*lib.VaultIDInternal__), len(x))
			for k, v := range x {
				ret[k] = v.Export()
			}
			return &ret
		})(v.Resources),
	}
}
func (v *VaultExportArg) Encode(enc rpc.Encoder) error {
	return enc.Encode(v.Export())
}

func (v *VaultExportArg) Decode(dec rpc.Decoder) error {
	var tmp VaultExportArgInternal__
	err := dec.Decode(&tmp)
	if err != nil {
		return err
	}
	*v = tmp.Import()
	return nil
}

func (v *VaultExportArg) Bytes() []byte { return nil }

type VaultInterface interface {
	VaultDescribe(context.Context, VaultDescribeArg) (lib.VaultManifest, error)
	VaultGet(context.Context, VaultGetArg) (lib.SignedVaultValue, error)
	VaultUpdate(context.Context, VaultUpdateArg) error
	VaultPublish(context.Context, VaultPublishArg) error
	VaultExport(context.Context, VaultExportArg) ([]lib.SignedVaultValue, error)
	ErrorWrapper() func(error) lib.Status
	CheckArgHeader(ctx context.Context, h lib.Header) error
	MakeResHeader() lib.Header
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
	MakeArgHeader  func() lib.Header
	CheckResHeader func(context.Context, lib.Header) error
}

func (c VaultClient) VaultDescribe(ctx context.Context, arg VaultDescribeArg) (res lib.VaultManifest, err error) {
	warg := &rpc.DataWrap[lib.Header, *VaultDescribeArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[lib.Header, lib.VaultManifestInternal__]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 0, "Vault.vaultDescribe"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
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
func (c VaultClient) VaultGet(ctx context.Context, arg VaultGetArg) (res lib.SignedVaultValue, err error) {
	warg := &rpc.DataWrap[lib.Header, *VaultGetArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[lib.Header, lib.SignedVaultValueInternal__]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 1, "Vault.vaultGet"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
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
func (c VaultClient) VaultUpdate(ctx context.Context, arg VaultUpdateArg) (err error) {
	warg := &rpc.DataWrap[lib.Header, *VaultUpdateArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[lib.Header, interface{}]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 2, "Vault.vaultUpdate"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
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
func (c VaultClient) VaultPublish(ctx context.Context, arg VaultPublishArg) (err error) {
	warg := &rpc.DataWrap[lib.Header, *VaultPublishArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[lib.Header, interface{}]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 3, "Vault.vaultPublish"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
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
func (c VaultClient) VaultExport(ctx context.Context, arg VaultExportArg) (res []lib.SignedVaultValue, err error) {
	warg := &rpc.DataWrap[lib.Header, *VaultExportArgInternal__]{
		Data: arg.Export(),
	}
	if c.MakeArgHeader != nil {
		warg.Header = c.MakeArgHeader()
	}
	var tmp rpc.DataWrap[lib.Header, [](*lib.SignedVaultValueInternal__)]
	err = c.Cli.Call2(ctx, rpc.NewMethodV2(VaultProtocolID, 4, "Vault.vaultExport"), warg, &tmp, 0*time.Millisecond, vaultErrorUnwrapperAdapter{h: c.ErrorUnwrapper})
	if err != nil {
		return
	}
	if c.CheckResHeader != nil {
		err = c.CheckResHeader(ctx, tmp.Header)
		if err != nil {
			return
		}
	}
	res = (func(x *[](*lib.SignedVaultValueInternal__)) (ret []lib.SignedVaultValue) {
		if x == nil || len(*x) == 0 {
			return nil
		}
		ret = make([]lib.SignedVaultValue, len(*x))
		for k, v := range *x {
			if v == nil {
				continue
			}
			ret[k] = (func(x *lib.SignedVaultValueInternal__) (ret lib.SignedVaultValue) {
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
func VaultProtocol(i VaultInterface) rpc.ProtocolV2 {
	return rpc.ProtocolV2{
		Name: "Vault",
		ID:   VaultProtocolID,
		Methods: map[rpc.Position]rpc.ServeHandlerDescriptionV2{
			0: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[lib.Header, *VaultDescribeArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[lib.Header, *VaultDescribeArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[lib.Header, *VaultDescribeArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						tmp, err := i.VaultDescribe(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[lib.Header, *lib.VaultManifestInternal__]{
							Data:   tmp.Export(),
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "vaultDescribe",
			},
			1: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[lib.Header, *VaultGetArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[lib.Header, *VaultGetArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[lib.Header, *VaultGetArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						tmp, err := i.VaultGet(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[lib.Header, *lib.SignedVaultValueInternal__]{
							Data:   tmp.Export(),
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "vaultGet",
			},
			2: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[lib.Header, *VaultUpdateArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[lib.Header, *VaultUpdateArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[lib.Header, *VaultUpdateArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						err := i.VaultUpdate(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[lib.Header, interface{}]{
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "vaultUpdate",
			},
			3: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[lib.Header, *VaultPublishArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[lib.Header, *VaultPublishArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[lib.Header, *VaultPublishArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						err := i.VaultPublish(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						ret := rpc.DataWrap[lib.Header, interface{}]{
							Header: i.MakeResHeader(),
						}
						return &ret, nil
					},
				},
				Name: "vaultPublish",
			},
			4: {
				ServeHandlerDescription: rpc.ServeHandlerDescription{
					MakeArg: func() interface{} {
						var ret rpc.DataWrap[lib.Header, *VaultExportArgInternal__]
						return &ret
					},
					Handler: func(ctx context.Context, args interface{}) (interface{}, error) {
						typedWrappedArg, ok := args.(*rpc.DataWrap[lib.Header, *VaultExportArgInternal__])
						if !ok {
							err := rpc.NewTypeError((*rpc.DataWrap[lib.Header, *VaultExportArgInternal__])(nil), args)
							return nil, err
						}
						if err := i.CheckArgHeader(ctx, typedWrappedArg.Header); err != nil {
							return nil, err
						}
						typedArg := typedWrappedArg.Data
						tmp, err := i.VaultExport(ctx, (typedArg.Import()))
						if err != nil {
							return nil, err
						}
						lst := (func(x []lib.SignedVaultValue) *[](*lib.SignedVaultValueInternal__) {
							if len(x) == 0 {
								return nil
							}
							ret := make([](*lib.SignedVaultValueInternal__), len(x))
							for k, v := range x {
								ret[k] = v.Export()
							}
							return &ret
						})(tmp)
						ret := rpc.DataWrap[lib.Header, [](*lib.SignedVaultValueInternal__)]{
							Header: i.MakeResHeader(),
						}
						if lst != nil {
							ret.Data = *lst
						}
						return &ret, nil
					},
				},
				Name: "vaultExport",
			},
		},
		WrapError: VaultMakeGenericErrorWrapper(i.ErrorWrapper()),
	}
}

func init() {
	rpc.AddUnique(VaultProtocolID)
}
