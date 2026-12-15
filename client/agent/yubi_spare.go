package agent

import (
	"context"
	"slices"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/client/libyubi"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
)

type spareEnrollment struct {
	device *prepareNewDeviceRes
	owner  lcl.YubiSpareOwner
	label  proto.DeviceLabelAndName
	bus    *libyubi.Dispatch
	card   proto.YubiCardID
}

// Check the owner and both slots before asking for the spare's PIN. Nothing
// about the earlier check is trusted when the caller returns with the PIN.
func prepareSpare(m libclient.MetaContext, s lcl.YubiSpare) (*spareEnrollment, error) {
	if s.Serial == 0 || s.Slot == s.PqSlot ||
		s.Slot < libyubi.SlotMin || s.Slot > libyubi.SlotMax ||
		s.PqSlot < libyubi.SlotMin || s.PqSlot > libyubi.SlotMax {
		return nil, core.YubiError("select a spare and two distinct retired PIV slots (0x82 through 0x95)")
	}
	name, normalized, err := core.FixAndNormalizeDeviceName(s.Name)
	if err != nil {
		return nil, err
	}
	label := proto.DeviceLabelAndName{
		Name: name,
		Label: proto.DeviceLabel{
			Name:       normalized,
			DeviceType: proto.DeviceType_YubiKey,
			Serial:     proto.FirstDeviceSerial,
		},
	}
	au, err := m.ActiveConnectedUser(&libclient.ACUOpts{AssertUnlocked: true})
	if err != nil {
		return nil, err
	}
	info := au.InfoCopy()
	yi := info.YubiInfo
	if yi == nil || yi.Card.Serial == 0 || yi.Card.Serial == s.Serial {
		return nil, core.YubiError("unlock the owner YubiKey and select a different YubiKey as the spare")
	}
	r, err := prepareNewDeviceFor(m, au, proto.OwnerRole)
	if err != nil {
		return nil, err
	}
	active, err := r.lke.user.FindDevice(info.Key)
	if err != nil {
		return nil, err
	}
	if active == nil || active.Status != proto.DeviceStatus_ACTIVE || active.Revoked != nil {
		return nil, core.YubiError("the current owner key is no longer active")
	}
	isOwner, err := active.Key.DstRole.Eq(proto.OwnerRole)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, core.RoleError("only an owner can register a recovery YubiKey")
	}
	if err := r.lke.CheckDeviceName(m.Ctx(), &label); err != nil {
		return nil, err
	}

	d := m.G().YubiDispatch()
	current, err := d.Explore(m.Ctx(), yi.Card)
	if err != nil {
		return nil, err
	}
	key, err := current.KeyAtSlot(yi.Key.Slot)
	if err != nil || !key.Key.Id.Eq(yi.Key.Id) {
		return nil, core.YubiError("the owner YubiKey has changed")
	}
	card, err := d.FindCardBySerial(m.Ctx(), s.Serial)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(card.EmptySlots, s.Slot) || !slices.Contains(card.EmptySlots, s.PqSlot) {
		return nil, core.YubiError("two verified empty PIV slots are required")
	}
	return &spareEnrollment{
		device: r, owner: lcl.YubiSpareOwner{Fqu: info.Fqu, Key: info.Key},
		label: label, bus: d, card: card.Id,
	}, nil
}

func (a *AgentConn) YubiCheckSpare(ctx context.Context, spare lcl.YubiSpare) (lcl.YubiSpareOwner, error) {
	r, err := prepareSpare(a.MetaContext(ctx), spare)
	if err != nil {
		return lcl.YubiSpareOwner{}, err
	}
	return r.owner, nil
}

func (a *AgentConn) YubiAddSpare(ctx context.Context, arg lcl.YubiAddSpareArg) error {
	if !arg.Pin.IsValid() {
		return core.YubiBadPINFormatError{}
	}
	if libyubi.IsDefaultPIN(arg.Pin) {
		return core.YubiDefaultPINError{}
	}
	m := a.MetaContext(ctx)
	r, err := prepareSpare(m, arg.Spare)
	if err != nil {
		return err
	}
	if !r.owner.Fqu.Eq(arg.Owner.Fqu) || !r.owner.Key.Eq(arg.Owner.Key) {
		return core.YubiError("the active owner changed during spare registration")
	}
	defer r.bus.ClearCardSecrets(r.card.Serial)
	if _, err := r.bus.InputPIN(ctx, r.card, arg.Pin); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.device.au != m.G().ActiveUser() {
		return core.YubiError("the active owner changed during spare registration")
	}
	if err := r.device.au.AssertUnlocked(ctx); err != nil {
		return err
	}
	// GenerateKeyHybrid rechecks both empty slots under one card transaction.
	// The general-purpose enrollment path also permits reuse of existing keys.
	keys, err := r.bus.GenerateKeyHybrid(ctx, r.card, arg.Spare.Slot, arg.Spare.PqSlot,
		proto.OwnerRole, r.device.hostID, &libyubi.GenerateKeyOpts{LockWithPIN: true})
	if err != nil {
		return err
	}
	return r.device.finishYubiNew(m, keys, proto.OwnerRole, r.label)
}
