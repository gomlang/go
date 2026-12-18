package ssa

import (
	"cmd/compile/internal/types"
	"fmt"
	"maps"
	"slices"
)

const goMLValidate = 64

type goMLSymbol struct {
	id     ID
	result int64
}

func (s goMLSymbol) String() string {
	if s.id == 0 {
		return "unknown"
	}
	if s.result != 0 {
		return fmt.Sprintf("v%d.%d", s.id, s.result-1)
	}
	return fmt.Sprintf("v%d", s.id)
}

type goMLInstruction struct {
	op  Op
	typ *types.Type
	aux Aux
	imm int64
}

func goMLInstructionOf(v *Value) goMLInstruction {
	return goMLInstruction{v.Op, v.Type, v.Aux, v.AuxInt}
}

type goMLScheduledValue struct {
	inst  goMLInstruction
	args  []ID
	block ID
	index int
	remat bool
}

type goMLScheduledBlock struct {
	kind         BlockKind
	preds, succs []Edge
	controls     []ID
}

type goMLAllocation struct {
	entry  ID
	old    map[ID]goMLScheduledValue
	blocks map[ID]goMLScheduledBlock
	remat  map[goMLInstruction][]ID
	symbol map[ID]goMLSymbol
}

func goMLValueIDs(vs []*Value) []ID {
	ids := make([]ID, len(vs))
	for i, v := range vs {
		ids[i] = v.ID
	}
	return ids
}

func goMLBeforeAllocation(f *Func) *goMLAllocation {
	a := &goMLAllocation{
		old:    make(map[ID]goMLScheduledValue, f.NumValues()),
		entry:  f.Entry.ID,
		blocks: make(map[ID]goMLScheduledBlock, len(f.Blocks)),
		remat:  make(map[goMLInstruction][]ID),
		symbol: make(map[ID]goMLSymbol, f.NumValues()),
	}
	for _, b := range f.Blocks {
		a.blocks[b.ID] = goMLScheduledBlock{b.Kind, slices.Clone(b.Preds), slices.Clone(b.Succs), goMLValueIDs(b.ControlValues())}
		for index, v := range b.Values {
			key := goMLInstructionOf(v)
			args := goMLValueIDs(v.Args)
			remat := v.rematerializeable()
			a.old[v.ID] = goMLScheduledValue{key, args, b.ID, index, remat}
			sym := goMLSymbol{id: v.ID}
			switch v.Op {
			case OpSelect0:
				sym = goMLSymbol{args[0], 1}
			case OpSelect1:
				sym = goMLSymbol{args[0], 2}
			case OpSelectN:
				sym = goMLSymbol{args[0], v.AuxInt + 1}
			}
			if remat {
				sym = a.literal(key, args)
				if sym.id == 0 {
					sym.id = v.ID
					a.remat[key] = append(a.remat[key], v.ID)
				}
			}
			a.symbol[v.ID] = sym
		}
	}
	return a
}

func (a *goMLAllocation) literal(key goMLInstruction, args []ID) goMLSymbol {
	for _, id := range a.remat[key] {
		if slices.Equal(args, a.old[id].args) {
			return goMLSymbol{id: id}
		}
	}
	return goMLSymbol{}
}

func (a *goMLAllocation) identify(v *Value) (goMLSymbol, error) {
	if sym, ok := a.symbol[v.ID]; ok {
		if sym.id == 0 {
			return sym, fmt.Errorf("%s: cyclic transfer", v)
		}
		return sym, nil
	}
	a.symbol[v.ID] = goMLSymbol{}
	var sym goMLSymbol
	switch v.Op {
	case OpLoadReg, OpStoreReg, OpCopy:
		if len(v.Args) != 1 {
			return sym, fmt.Errorf("%s: malformed %s", v, v.Op)
		}
		source, err := a.identify(v.Args[0])
		if err != nil {
			return sym, err
		}
		sym = source
	case OpClobberReg:
		sym.id = v.ID
	default:
		sym = a.literal(goMLInstructionOf(v), goMLValueIDs(v.Args))
		if sym.id == 0 {
			return sym, fmt.Errorf("%s: unexpected instruction or changed rematerialization %s", v, v.Op)
		}
	}
	a.symbol[v.ID] = sym
	return sym, nil
}

func (a *goMLAllocation) operands(what string, op Op, args []*Value, old []ID) error {
	if len(args) != len(old) {
		return fmt.Errorf("%s: got %d operands, want %d", what, len(args), len(old))
	}
	swapped := opcodeTable[op].commutative && len(args) >= 2 && a.symbol[args[0].ID] == a.symbol[old[1]] && a.symbol[args[1].ID] == a.symbol[old[0]]
	for i, arg := range args {
		if swapped && i < 2 {
			continue
		}
		if got, want := a.symbol[arg.ID], a.symbol[old[i]]; got != want {
			return fmt.Errorf("%s: operand %d has %s via %s, want %s", what, i, got, arg, want)
		}
	}
	return nil
}

type goMLContents map[Location]goMLSymbol

func goMLHome(f *Func, v *Value) Location {
	switch loc := f.getHome(v.ID).(type) {
	case *Register:
		return loc
	case LocalSlot:
		return LocalSlot{N: loc.N, Off: loc.Off}
	}
	return nil
}

func (s goMLContents) read(f *Func, v *Value, want goMLSymbol) error {
	loc := goMLHome(f, v)
	if loc == nil || opcodeTable[v.Op].fixedReg {
		return nil
	}
	if got := s[loc]; got != want {
		return fmt.Errorf("%s in %s holds %s, want %s", v, f.getHome(v.ID), got, want)
	}
	return nil
}

func (a *goMLAllocation) simulate(b *Block, s goMLContents, check bool) error {
	f := b.Func
	for _, v := range b.Values {
		loc := goMLHome(f, v)
		sym := a.symbol[v.ID]
		if check && v.Op != OpPhi {
			for i, arg := range v.Args {
				if err := s.read(f, arg, a.symbol[arg.ID]); err != nil {
					return fmt.Errorf("%s %s %s operand %d: %w", b, v, v.Op, i, err)
				}
			}
		}
		switch v.Op {
		case OpSelect0, OpSelect1, OpSelectN, OpArgIntReg, OpArgFloatReg:
			if check {
				if err := s.read(f, v, sym); err != nil {
					return fmt.Errorf("%s %s: %w", b, v.Op, err)
				}
			}
			continue
		case OpClobberReg:
			delete(s, loc)
			continue
		}
		reg := opcodeTable[v.Op].reg
		if v.Op.IsCall() {
			if ac, ok := v.Aux.(*AuxCall); ok && ac.reg != nil {
				reg = *ac.Reg(&reg, f.Config)
			}
		}
		if reg.clobbers != 0 {
			for loc := range s {
				if r, ok := loc.(*Register); ok && reg.clobbers&(1<<r.num) != 0 {
					delete(s, r)
				}
			}
		}
		if reg.clobbersArg0 {
			delete(s, goMLHome(f, v.Args[0]))
		}
		if reg.clobbersArg1 {
			delete(s, goMLHome(f, v.Args[1]))
		}
		if tmp := f.tempRegs[v.ID]; tmp != nil {
			delete(s, tmp)
		}
		if loc != nil {
			s[loc] = sym
			continue
		}
		var results []Location
		switch out := f.getHome(v.ID).(type) {
		case LocPair:
			results = out[:]
		case LocResults:
			results = out
		}
		for i, r := range results {
			if r != nil {
				s[r] = goMLSymbol{v.ID, int64(i + 1)}
			}
		}
	}
	if check {
		for _, v := range b.ControlValues() {
			if err := s.read(f, v, a.symbol[v.ID]); err != nil {
				return fmt.Errorf("%s control: %w", b, err)
			}
		}
	}
	return nil
}

func goMLCheckTransfer(f *Func, v *Value) error {
	dest := goMLHome(f, v)
	_, reg := dest.(*Register)
	_, slot := dest.(LocalSlot)
	if v.Op == OpClobberReg {
		if !reg {
			return fmt.Errorf("%s: clobber without register", v)
		}
		return nil
	}
	if v.Op != OpStoreReg && v.Op != OpLoadReg && v.Op != OpCopy {
		return nil
	}
	source := goMLHome(f, v.Args[0])
	_, sourceReg := source.(*Register)
	_, sourceSlot := source.(LocalSlot)
	if v.OnWasmStack && dest == nil {
		reg = true
	}
	switch v.Op {
	case OpStoreReg:
		if sourceReg && slot {
			return nil
		}
	case OpLoadReg:
		if sourceSlot && reg {
			return nil
		}
	case OpCopy:
		if sourceReg && reg {
			return nil
		}
	}
	return fmt.Errorf("%s: invalid %s from %v to %v", v, v.Op, source, dest)
}

func (a goMLAllocation) check(f *Func) error {
	if f.Entry.ID != a.entry || len(a.blocks) != len(f.Blocks) {
		return fmt.Errorf("entry or block count changed")
	}
	a.symbol = maps.Clone(a.symbol)
	seen := make(map[ID]bool, f.NumValues())
	for _, b := range f.Blocks {
		for _, v := range b.Values {
			if _, err := a.identify(v); err != nil {
				return fmt.Errorf("%s: %w", b, err)
			}
			if seen[v.ID] {
				return fmt.Errorf("%s: repeated instruction %s", b, v)
			}
			seen[v.ID] = true
		}
	}
	for id, original := range a.old {
		if !seen[id] && !original.remat {
			return fmt.Errorf("b%d: missing v%d %s", original.block, id, original.inst.op)
		}
	}
	for _, b := range f.Blocks {
		block, ok := a.blocks[b.ID]
		if !ok || block.kind != b.Kind || !slices.Equal(block.preds, b.Preds) || !slices.Equal(block.succs, b.Succs) {
			return fmt.Errorf("%s: control flow changed", b)
		}
		for _, v := range b.ControlValues() {
			if !seen[v.ID] {
				return fmt.Errorf("%s: missing control %s", b, v)
			}
		}
		if err := a.operands(b.String()+" control", OpInvalid, b.ControlValues(), block.controls); err != nil {
			return err
		}
		last := -1
		for _, v := range b.Values {
			for _, arg := range v.Args {
				if !seen[arg.ID] {
					return fmt.Errorf("%s %s: missing operand %s", b, v, arg)
				}
			}
			original, ok := a.old[v.ID]
			if !ok {
				if err := goMLCheckTransfer(f, v); err != nil {
					return fmt.Errorf("%s: %w", b, err)
				}
				continue
			}
			if original.block != b.ID || original.index <= last {
				return fmt.Errorf("%s %s: instruction order changed", b, v)
			}
			last = original.index
			args := original.args
			if original.inst.op == OpKeepAlive && (v.Op == OpCopy || v.Op == OpVarLive) {
				args = args[1:]
			} else if goMLInstructionOf(v) != original.inst {
				return fmt.Errorf("%s %s: original %s instruction changed to %s", b, v, original.inst.op, v.Op)
			}
			if err := a.operands(fmt.Sprintf("%s %s %s", b, v, v.Op), v.Op, v.Args, args); err != nil {
				return err
			}
		}
	}
	in := make([]goMLContents, f.NumBlocks())
	out := make([]goMLContents, f.NumBlocks())
	in[f.Entry.ID] = goMLContents{}
	for _, v := range f.Entry.Values {
		if v.Op == OpArgIntReg || v.Op == OpArgFloatReg {
			if reg, ok := f.getHome(v.ID).(*Register); ok {
				in[f.Entry.ID][reg] = a.symbol[v.ID]
			}
		}
	}
	work := []*Block{f.Entry}
	queued := make([]bool, f.NumBlocks())
	for len(work) != 0 {
		b := work[0]
		work = work[1:]
		queued[b.ID] = false
		state := maps.Clone(in[b.ID])
		if err := a.simulate(b, state, false); err != nil {
			return err
		}
		out[b.ID] = state
		for _, e := range b.Succs {
			next := in[e.b.ID]
			if next == nil {
				in[e.b.ID] = maps.Clone(state)
			} else {
				size := len(next)
				for loc, sym := range next {
					if state[loc] != sym {
						delete(next, loc)
					}
				}
				if len(next) == size {
					continue
				}
			}
			if !queued[e.b.ID] {
				work = append(work, e.b)
				queued[e.b.ID] = true
			}
		}
	}
	for _, b := range f.Blocks {
		if in[b.ID] == nil {
			continue
		}
		for _, v := range b.Values {
			if v.Op != OpPhi {
				continue
			}
			for i, pred := range b.Preds {
				if out[pred.b.ID] == nil {
					continue
				}
				if goMLHome(f, v.Args[i]) != goMLHome(f, v) {
					return fmt.Errorf("%s -> %s %s Phi: input %s has wrong location", pred.b, b, v, v.Args[i])
				}
				want := a.symbol[a.old[v.ID].args[i]]
				if err := out[pred.b.ID].read(f, v, want); err != nil {
					return fmt.Errorf("%s -> %s Phi: %w", pred.b, b, err)
				}
			}
		}
		if err := a.simulate(b, in[b.ID], true); err != nil {
			return err
		}
	}
	return nil
}
