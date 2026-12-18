// Code generated from _gen/*.rules using 'go generate'; DO NOT EDIT.
package ssa

import "cmd/compile/internal/base"
import "cmd/compile/internal/ir"
import "cmd/compile/internal/types"
import "cmd/internal/obj"
import "cmd/internal/obj/s390x"
import "internal/buildcfg"
import "math"
import "math/bits"

const goMLRuleSlots = 37

func (r *GoMLRewrite) ruleAux(id uint16) Aux {
	switch id {
	case 0:
		return symToAux(auxToSym(r.aux[2]))
	case 1:
		return symToAux(auxToSym(r.aux[1]))
	case 2:
		return symToAux(auxToSym(r.aux[0]))
	case 3:
		return symToAux(mergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])))
	case 4:
		return symToAux(mergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[2])))
	case 5:
		return panicBoundsCCToAux(PanicBoundsCC{Cx: int64(auxIntToInt32(r.nums[1])), Cy: auxToPanicBoundsC(r.aux[0]).C})
	case 6:
		return panicBoundsCToAux(PanicBoundsC{C: int64(auxIntToInt32(r.nums[2]))})
	case 7:
		return panicBoundsCToAux(PanicBoundsC{C: int64(auxIntToInt32(r.nums[1]))})
	case 8:
		return panicBoundsCCToAux(PanicBoundsCC{Cx: int64(auxIntToInt32(r.nums[1]))<<32 + int64(uint32(auxIntToInt32(r.nums[2]))), Cy: auxToPanicBoundsC(r.aux[0]).C})
	case 9:
		return panicBoundsCToAux(PanicBoundsC{C: int64(auxIntToInt32(r.nums[3]))})
	case 10:
		return panicBoundsCToAux(PanicBoundsC{C: int64(auxIntToInt32(r.nums[1]))<<32 + int64(uint32(auxIntToInt32(r.nums[2])))})
	case 11:
		return panicBoundsCCToAux(PanicBoundsCC{Cx: auxToPanicBoundsC(r.aux[0]).C, Cy: auxIntToInt64(r.nums[1])})
	case 12:
		return panicBoundsCCToAux(PanicBoundsCC{Cx: auxIntToInt64(r.nums[1]), Cy: auxToPanicBoundsC(r.aux[0]).C})
	case 13:
		return panicBoundsCToAux(PanicBoundsC{C: auxIntToInt64(r.nums[2])})
	case 14:
		return panicBoundsCToAux(PanicBoundsC{C: auxIntToInt64(r.nums[1])})
	case 15:
		return symToAux(auxToSym(r.aux[3]))
	case 16:
		return symToAux(makeJumpTableSym(r.block))
	case 17:
		return int64ToAux(auxToType(r.aux[0]).Alignment())
	case 18:
		return s390xRotateParamsToAux(s390x.NewRotateParams(59, 60, 3))
	case 19:
		return s390xCCMaskToAux(s390x.Equal)
	case 20:
		return s390xCCMaskToAux(s390x.Less)
	case 21:
		return s390xCCMaskToAux(s390x.NotEqual)
	case 22:
		return s390xCCMaskToAux(s390x.LessOrEqual)
	case 23:
		return s390xCCMaskToAux(s390x.GreaterOrEqual)
	case 24:
		return s390xRotateParamsToAux(*s390x.NewRotateParams(0, 63, 0).OutMerge(uint64(auxIntToInt64(r.nums[2]))))
	case 25:
		return s390xCCMaskToAux(auxToS390xCCMask(r.aux[0]).ReverseComparison())
	case 26:
		return s390xRotateParamsToAux(*auxToS390xRotateParams(r.aux[1]).OutMerge(0x000000ff))
	case 27:
		return s390xRotateParamsToAux(*auxToS390xRotateParams(r.aux[1]).OutMerge(0x0000ffff))
	case 28:
		return s390xRotateParamsToAux(*auxToS390xRotateParams(r.aux[1]).OutMerge(0xffffffff))
	case 29:
		return s390xRotateParamsToAux(*auxToS390xRotateParams(r.aux[0]).InMerge(0xffffffff))
	case 30:
		return s390xRotateParamsToAux(*auxToS390xRotateParams(r.aux[0]).InMerge(0x0000ffff))
	case 31:
		return s390xRotateParamsToAux(*auxToS390xRotateParams(r.aux[0]).InMerge(0x000000ff))
	case 32:
		return s390xRotateParamsToAux((*auxToS390xRotateParams(r.aux[0]).InMerge(^uint64(0) << auxIntToUint8(r.nums[1]))).RotateLeft(auxIntToUint8(r.nums[1])))
	case 33:
		return s390xRotateParamsToAux((*auxToS390xRotateParams(r.aux[0]).InMerge(^uint64(0) >> auxIntToUint8(r.nums[1]))).RotateLeft(-auxIntToUint8(r.nums[1])))
	case 34:
		return s390xRotateParamsToAux((*auxToS390xRotateParams(r.aux[0]).InMerge(auxToS390xRotateParams(r.aux[1]).OutMask())).RotateLeft(auxToS390xRotateParams(r.aux[1]).Amount))
	case 35:
		return s390xRotateParamsToAux(s390x.NewRotateParams(auxToS390xRotateParams(r.aux[0]).Start, auxToS390xRotateParams(r.aux[0]).Start, -auxToS390xRotateParams(r.aux[0]).Start&63))
	case 36:
		return s390xRotateParamsToAux(s390x.NewRotateParams(0, 63, uint8(auxIntToInt64(r.nums[2])&63)))
	case 37:
		return s390xRotateParamsToAux(s390x.NewRotateParams(uint8(max(0, int8(auxIntToUint8(r.nums[1])-auxIntToUint8(r.nums[0])))), 63-auxIntToUint8(r.nums[0]), uint8(int8(auxIntToUint8(r.nums[0])-auxIntToUint8(r.nums[1]))&63)))
	case 38:
		return s390xRotateParamsToAux((*s390x.NewRotateParams(0, 63-auxIntToUint8(r.nums[0]), auxIntToUint8(r.nums[0])).InMerge(auxToS390xRotateParams(r.aux[1]).OutMask())).RotateLeft(auxToS390xRotateParams(r.aux[1]).Amount))
	case 39:
		return s390xRotateParamsToAux(s390x.NewRotateParams(auxIntToUint8(r.nums[0]), uint8(min(63, int8(63-auxIntToUint8(r.nums[1])+auxIntToUint8(r.nums[0])))), uint8(int8(auxIntToUint8(r.nums[1])-auxIntToUint8(r.nums[0]))&63)))
	case 40:
		return s390xRotateParamsToAux((*s390x.NewRotateParams(auxIntToUint8(r.nums[0]), 63, -auxIntToUint8(r.nums[0])&63).InMerge(auxToS390xRotateParams(r.aux[1]).OutMask())).RotateLeft(auxToS390xRotateParams(r.aux[1]).Amount))
	case 41:
		return s390xCCMaskToAux(auxToS390xCCMask(r.aux[0]) &^ s390x.Unordered)
	case 42:
		return s390xCCMaskToAux(s390x.Greater)
	case 43:
		return s390xCCMaskToAux(auxToS390xCCMask(r.aux[0]))
	case 44:
		return s390xCCMaskToAux(s390x.NoCarry)
	case 45:
		return s390xCCMaskToAux(s390x.Carry)
	case 46:
		return s390xCCMaskToAux(s390x.NoBorrow)
	case 47:
		return s390xCCMaskToAux(s390x.Borrow)
	case 48:
		return s390xCCMaskToAux(auxToS390xCCMask(r.aux[1]))
	case 49:
		return s390xCCMaskToAux(s390x.LessOrGreater)
	case 50:
		return typeToAux((&r.f.Config.Types).Float32)
	case 51:
		return typeToAux((&r.f.Config.Types).Float64)
	case 52:
		return typeToAux((&r.f.Config.Types).Int)
	case 53:
		return typeToAux((&r.f.Config.Types).BytePtr)
	case 54:
		return typeToAux(auxToType(r.aux[0]).Elem().PtrTo())
	case 55:
		return typeToAux((&r.f.Config.Types).Uintptr)
	case 56:
		return typeToAux(r.values[3].Type)
	case 57:
		return typeToAux(r.values[4].Type)
	case 58:
		return symToAux(r.f.fe.StringData(auxToString(r.aux[0])))
	case 59:
		return typeToAux(auxToType(r.aux[0]))
	case 60:
		return typeToAux(auxToType(r.aux[3]))
	case 61:
		return typeToAux(auxToType(r.aux[7]))
	case 62:
		return typeToAux(auxToType(r.aux[11]))
	case 63:
		return typeToAux(auxToType(r.aux[15]))
	case 64:
		return typeToAux(auxToType(r.aux[4]))
	case 65:
		return typeToAux(auxToType(r.aux[8]))
	case 66:
		return typeToAux(auxToType(r.aux[12]))
	case 67:
		return typeToAux(auxToType(r.aux[16]))
	case 68:
		return typeToAux(types.Types[types.TUINT8])
	case 69:
		return symToAux(ir.Syms.Zerobase)
	case 70:
		return callToAux(auxToCall(r.aux[0]))
	case 71:
		return symToAux(auxToSym(r.aux[5]))
	}
	panic("invalid GoML rule expression")
}
func (r *GoMLRewrite) ruleBlock(id uint16) *Block {
	switch id {
	case 0:
		return r.values[1].Block
	case 1:
		return r.block.Func.Entry
	case 2:
		return r.values[5].Block
	case 3:
		return r.values[7].Block
	case 4:
		return r.values[9].Block
	case 5:
		return r.values[11].Block
	}
	panic("invalid GoML rule expression")
}
func (r *GoMLRewrite) ruleInt(id uint16) int64 {
	switch id {
	case 0:
		return int32ToAuxInt(auxIntToInt32(r.nums[2]))
	case 1:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]))
	case 2:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]))
	case 3:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + auxIntToInt32(r.nums[1]))
	case 4:
		return valAndOffToAuxInt(auxIntToValAndOff(r.nums[0]).addOffset32(auxIntToInt32(r.nums[1])))
	case 5:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + auxIntToInt32(r.nums[2]))
	case 6:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) & auxIntToInt32(r.nums[1]))
	case 7:
		return int32ToAuxInt(0)
	case 8:
		return int8ToAuxInt(int8(auxIntToInt32(r.nums[2])))
	case 9:
		return int8ToAuxInt(int8(auxIntToInt32(r.nums[1])))
	case 10:
		return valAndOffToAuxInt(makeValAndOff(int32(auxIntToInt8(r.nums[0])), auxIntToInt32(r.nums[1])))
	case 11:
		return valAndOffToAuxInt(makeValAndOff(int32(int8(auxIntToInt32(r.nums[2]))), auxIntToInt32(r.nums[0])))
	case 12:
		return valAndOffToAuxInt(makeValAndOff(int32(auxIntToInt32(r.nums[0])), auxIntToInt32(r.nums[1])))
	case 13:
		return valAndOffToAuxInt(makeValAndOff(auxIntToInt32(r.nums[2]), auxIntToInt32(r.nums[0])))
	case 14:
		return int16ToAuxInt(int16(auxIntToInt32(r.nums[2])))
	case 15:
		return int16ToAuxInt(int16(auxIntToInt32(r.nums[1])))
	case 16:
		return valAndOffToAuxInt(makeValAndOff(int32(auxIntToInt16(r.nums[0])), auxIntToInt32(r.nums[1])))
	case 17:
		return valAndOffToAuxInt(makeValAndOff(int32(int16(auxIntToInt32(r.nums[2]))), auxIntToInt32(r.nums[0])))
	case 18:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + 2*auxIntToInt32(r.nums[2]))
	case 19:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + 4*auxIntToInt32(r.nums[2]))
	case 20:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + 8*auxIntToInt32(r.nums[2]))
	case 21:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]))
	case 22:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) & 0x7f)
	case 23:
		return int32ToAuxInt(int32(int8(read8(auxToSym(r.aux[0]), int64(auxIntToInt32(r.nums[0]))))))
	case 24:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) & 0xff)
	case 25:
		return int32ToAuxInt(int32(read8(auxToSym(r.aux[0]), int64(auxIntToInt32(r.nums[0])))))
	case 26:
		return int32ToAuxInt(int32(read32(auxToSym(r.aux[0]), int64(auxIntToInt32(r.nums[0])), r.f.Config.ctxt.Arch.ByteOrder)))
	case 27:
		return float64ToAuxInt(auxIntToFloat64(r.nums[0]))
	case 28:
		return float32ToAuxInt(auxIntToFloat32(r.nums[0]))
	case 29:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) & 0x7fff)
	case 30:
		return int32ToAuxInt(int32(int16(read16(auxToSym(r.aux[0]), int64(auxIntToInt32(r.nums[0])), r.f.Config.ctxt.Arch.ByteOrder))))
	case 31:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) & 0xffff)
	case 32:
		return int32ToAuxInt(int32(read16(auxToSym(r.aux[0]), int64(auxIntToInt32(r.nums[0])), r.f.Config.ctxt.Arch.ByteOrder)))
	case 33:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) * auxIntToInt32(r.nums[1]))
	case 34:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[0]) + 1)))
	case 35:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[0]) - 1)))
	case 36:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[0]) - 2)))
	case 37:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[0]) - 4)))
	case 38:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[0]) - 8)))
	case 39:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[0]) / 3)))
	case 40:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[0]) / 5)))
	case 41:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[0]) / 9)))
	case 42:
		return int32ToAuxInt(-auxIntToInt32(r.nums[1]))
	case 43:
		return int32ToAuxInt(^auxIntToInt32(r.nums[1]))
	case 44:
		return int32ToAuxInt(-1)
	case 45:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) | auxIntToInt32(r.nums[1]))
	case 46:
		return int8ToAuxInt(int8(auxIntToInt32(r.nums[2]) & 7))
	case 47:
		return int32ToAuxInt(auxIntToInt32(r.nums[2]) & 31)
	case 48:
		return int16ToAuxInt(int16(auxIntToInt32(r.nums[2]) & 15))
	case 49:
		return int8ToAuxInt(int8(min(int64(auxIntToInt32(r.nums[2])&31), 7)))
	case 50:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) >> uint64(auxIntToInt8(r.nums[0])))
	case 51:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) >> uint64(auxIntToInt32(r.nums[0])))
	case 52:
		return int16ToAuxInt(int16(min(int64(auxIntToInt32(r.nums[2])&31), 15)))
	case 53:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) >> uint64(auxIntToInt16(r.nums[0])))
	case 54:
		return int32ToAuxInt(1)
	case 55:
		return int8ToAuxInt(int8(auxIntToInt32(r.nums[2]) & 31))
	case 56:
		return int16ToAuxInt(int16(auxIntToInt32(r.nums[2]) & 31))
	case 57:
		return int32ToAuxInt(-auxIntToInt32(r.nums[0]))
	case 58:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) ^ auxIntToInt32(r.nums[1]))
	case 59:
		return int16ToAuxInt(8)
	case 60:
		return int32ToAuxInt(int32(auxIntToInt16(r.nums[0])))
	case 61:
		return int32ToAuxInt(int32(auxIntToInt8(r.nums[0])))
	case 62:
		return int32ToAuxInt(b2i32(auxIntToBool(r.nums[0])))
	case 63:
		return int32ToAuxInt(0x10000)
	case 64:
		return int32ToAuxInt(0x100)
	case 65:
		return int16ToAuxInt(32)
	case 66:
		return int32ToAuxInt(32)
	case 67:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[2])))
	case 68:
		return int16ToAuxInt(0)
	case 69:
		return int8ToAuxInt(32)
	case 70:
		return int8ToAuxInt(0)
	case 71:
		return int32ToAuxInt(2)
	case 72:
		return int32ToAuxInt(4)
	case 73:
		return int32ToAuxInt(3)
	case 74:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) - auxIntToInt64(r.nums[0])%4)
	case 75:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[0]) % 4))
	case 76:
		return int64ToAuxInt(10 * (128 - auxIntToInt64(r.nums[0])/4))
	case 77:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[0]) / 4))
	case 78:
		return float32ToAuxInt(float32(math.Copysign(0, -1)))
	case 79:
		return float64ToAuxInt(math.Copysign(0, -1))
	case 80:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[0])))
	case 81:
		return int16ToAuxInt(16)
	case 82:
		return int32ToAuxInt(16)
	case 83:
		return int16ToAuxInt(int16(auxIntToInt64(r.nums[2])))
	case 84:
		return int8ToAuxInt(16)
	case 85:
		return int16ToAuxInt(15)
	case 86:
		return int32ToAuxInt(31)
	case 87:
		return int32ToAuxInt(8)
	case 88:
		return int8ToAuxInt(int8(auxIntToInt64(r.nums[2])))
	case 89:
		return int8ToAuxInt(8)
	case 90:
		return int8ToAuxInt(7)
	case 91:
		return valAndOffToAuxInt(0)
	case 92:
		return valAndOffToAuxInt(makeValAndOff(0, 2))
	case 93:
		return valAndOffToAuxInt(makeValAndOff(0, 0))
	case 94:
		return valAndOffToAuxInt(makeValAndOff(0, 4))
	case 95:
		return valAndOffToAuxInt(makeValAndOff(0, 3))
	case 96:
		return valAndOffToAuxInt(makeValAndOff(0, 8))
	case 97:
		return valAndOffToAuxInt(makeValAndOff(0, 12))
	case 98:
		return int64ToAuxInt(1 * (128 - auxIntToInt64(r.nums[0])/4))
	case 99:
		return int8ToAuxInt(auxIntToValAndOff(r.nums[0]).Val8())
	case 100:
		return int32ToAuxInt(auxIntToValAndOff(r.nums[0]).Off())
	case 101:
		return int32ToAuxInt(auxIntToValAndOff(r.nums[0]).Val())
	case 102:
		return int16ToAuxInt(auxIntToValAndOff(r.nums[0]).Val16())
	case 103:
		return int32ToAuxInt(-2)
	case 104:
		return valAndOffToAuxInt(ValAndOff(auxIntToValAndOff(r.nums[0])).addOffset32(auxIntToInt32(r.nums[1])))
	case 105:
		return int64ToAuxInt(int64(auxIntToInt32(r.nums[0])) + auxIntToInt64(r.nums[1]))
	case 106:
		return int8ToAuxInt(int8(log64u(uint64(^auxIntToInt64(r.nums[1])))))
	case 107:
		return int64ToAuxInt(0)
	case 108:
		return int64ToAuxInt(int64(auxIntToInt32(r.nums[0])) & auxIntToInt64(r.nums[1]))
	case 109:
		return int32ToAuxInt(1 << 8)
	case 110:
		return int32ToAuxInt(1 << 16)
	case 111:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) ^ (1 << uint32(auxIntToInt8(r.nums[0]))))
	case 112:
		return int8ToAuxInt(auxIntToInt8(r.nums[0]) + auxIntToInt8(r.nums[1]))
	case 113:
		return int8ToAuxInt(auxIntToInt8(r.nums[0]) - 1)
	case 114:
		return int8ToAuxInt(auxIntToInt8(r.nums[0]) - auxIntToInt8(r.nums[1]))
	case 115:
		return int8ToAuxInt(auxIntToInt8(r.nums[0]))
	case 116:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) &^ (1 << uint32(auxIntToInt8(r.nums[0]))))
	case 117:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) | (1 << uint32(auxIntToInt8(r.nums[0]))))
	case 118:
		return int32ToAuxInt(127)
	case 119:
		return valAndOffToAuxInt(makeValAndOff(auxIntToInt32(r.nums[0]), auxIntToInt32(r.nums[1])))
	case 120:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[1])))
	case 121:
		return valAndOffToAuxInt(makeValAndOff(int32(auxIntToInt64(r.nums[2])), auxIntToInt32(r.nums[0])))
	case 122:
		return int8ToAuxInt(2)
	case 123:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + int32(auxIntToInt64(r.nums[2]))*2)
	case 124:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + int32(auxIntToInt32(r.nums[2]))*2)
	case 125:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + int32(auxIntToInt64(r.nums[2]))*4)
	case 126:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + int32(auxIntToInt32(r.nums[2]))*4)
	case 127:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + int32(auxIntToInt64(r.nums[2]))*8)
	case 128:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + int32(auxIntToInt32(r.nums[2]))*8)
	case 129:
		return int64ToAuxInt(int64(int8(read8(auxToSym(r.aux[0]), int64(auxIntToInt32(r.nums[0]))))))
	case 130:
		return valAndOffToAuxInt(makeValAndOff(int32(int8(auxIntToInt64(r.nums[2]))), auxIntToInt32(r.nums[0])))
	case 131:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) & 0x7fffffff)
	case 132:
		return int64ToAuxInt(int64(int32(read32(auxToSym(r.aux[0]), int64(auxIntToInt32(r.nums[0])), r.f.Config.ctxt.Arch.ByteOrder))))
	case 133:
		return int64ToAuxInt(int64(read32(auxToSym(r.aux[0]), int64(auxIntToInt32(r.nums[0])), r.f.Config.ctxt.Arch.ByteOrder)))
	case 134:
		return valAndOffToAuxInt(makeValAndOff(int32(auxIntToInt32(r.nums[2])), auxIntToInt32(r.nums[0])))
	case 135:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + 8)
	case 136:
		return int64ToAuxInt(int64(read64(auxToSym(r.aux[2]), int64(auxIntToInt32(r.nums[2]))+8, r.f.Config.ctxt.Arch.ByteOrder)))
	case 137:
		return int64ToAuxInt(int64(read64(auxToSym(r.aux[2]), int64(auxIntToInt32(r.nums[2])), r.f.Config.ctxt.Arch.ByteOrder)))
	case 138:
		return int64ToAuxInt(int64(read64(auxToSym(r.aux[0]), int64(auxIntToInt32(r.nums[0])), r.f.Config.ctxt.Arch.ByteOrder)))
	case 139:
		return valAndOffToAuxInt(makeValAndOff(int32(auxIntToInt8(r.nums[2])), auxIntToInt32(r.nums[0])))
	case 140:
		return valAndOffToAuxInt(makeValAndOff(0, auxIntToValAndOff(r.nums[2]).Off()))
	case 141:
		return valAndOffToAuxInt(makeValAndOff(0, auxIntToValAndOff(r.nums[0]).Off()))
	case 142:
		return int64ToAuxInt(int64(math.Float64bits(auxIntToFloat64(r.nums[2]))))
	case 143:
		return int32ToAuxInt(int32(math.Float32bits(auxIntToFloat32(r.nums[2]))))
	case 144:
		return int64ToAuxInt(int64(int16(read16(auxToSym(r.aux[0]), int64(auxIntToInt32(r.nums[0])), r.f.Config.ctxt.Arch.ByteOrder))))
	case 145:
		return valAndOffToAuxInt(makeValAndOff(int32(int16(auxIntToInt64(r.nums[2]))), auxIntToInt32(r.nums[0])))
	case 146:
		return int64ToAuxInt(int64(auxIntToInt32(r.nums[0])) * auxIntToInt64(r.nums[1]))
	case 147:
		return int64ToAuxInt(-auxIntToInt64(r.nums[1]))
	case 148:
		return int64ToAuxInt(^auxIntToInt64(r.nums[1]))
	case 149:
		return int8ToAuxInt(int8(log64u(uint64(auxIntToInt64(r.nums[1])))))
	case 150:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) | auxIntToInt64(r.nums[2]))
	case 151:
		return int64ToAuxInt(-1)
	case 152:
		return int64ToAuxInt(int64(auxIntToInt32(r.nums[0])) | auxIntToInt64(r.nums[1]))
	case 153:
		return int8ToAuxInt(int8(auxIntToInt64(r.nums[2]) & 7))
	case 154:
		return int8ToAuxInt(int8(auxIntToInt64(r.nums[2]) & 31))
	case 155:
		return int8ToAuxInt(int8(auxIntToInt64(r.nums[2]) & 63))
	case 156:
		return int8ToAuxInt(int8(auxIntToInt32(r.nums[2]) & 63))
	case 157:
		return int8ToAuxInt(int8(auxIntToInt64(r.nums[2]) & 15))
	case 158:
		return int8ToAuxInt(int8(auxIntToInt32(r.nums[2]) & 15))
	case 159:
		return int8ToAuxInt(int8((-auxIntToInt64(r.nums[2])) & 7))
	case 160:
		return int8ToAuxInt(int8((-auxIntToInt32(r.nums[2])) & 7))
	case 161:
		return int8ToAuxInt(int8((-auxIntToInt64(r.nums[2])) & 31))
	case 162:
		return int8ToAuxInt(int8((-auxIntToInt32(r.nums[2])) & 31))
	case 163:
		return int8ToAuxInt(int8((-auxIntToInt64(r.nums[2])) & 63))
	case 164:
		return int8ToAuxInt(int8((-auxIntToInt32(r.nums[2])) & 63))
	case 165:
		return int8ToAuxInt(int8((-auxIntToInt64(r.nums[2])) & 15))
	case 166:
		return int8ToAuxInt(int8((-auxIntToInt32(r.nums[2])) & 15))
	case 167:
		return int8ToAuxInt(int8(min(int64(auxIntToInt64(r.nums[2]))&31, 7)))
	case 168:
		return int8ToAuxInt(int8(min(int64(auxIntToInt32(r.nums[2]))&31, 7)))
	case 169:
		return int64ToAuxInt(int64(int8(auxIntToInt64(r.nums[1]))) >> uint64(auxIntToInt8(r.nums[0])))
	case 170:
		return int64ToAuxInt(int64(int32(auxIntToInt64(r.nums[1]))) >> uint64(auxIntToInt8(r.nums[0])))
	case 171:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) >> uint64(auxIntToInt8(r.nums[0])))
	case 172:
		return int8ToAuxInt(int8(min(int64(auxIntToInt64(r.nums[2]))&31, 15)))
	case 173:
		return int8ToAuxInt(int8(min(int64(auxIntToInt32(r.nums[2]))&31, 15)))
	case 174:
		return int64ToAuxInt(int64(int16(auxIntToInt64(r.nums[1]))) >> uint64(auxIntToInt8(r.nums[0])))
	case 175:
		return boolToAuxInt(true)
	case 176:
		return boolToAuxInt(false)
	case 177:
		return int8ToAuxInt(int8(log32u(uint32(auxIntToInt32(r.nums[1])))))
	case 178:
		return int8ToAuxInt(int8(log64u(uint64(auxIntToInt64(r.nums[2])))))
	case 179:
		return int8ToAuxInt(63)
	case 180:
		return int8ToAuxInt(31)
	case 181:
		return int8ToAuxInt(int8(log32u(uint32(auxIntToInt32(r.nums[2])))))
	case 182:
		return int8ToAuxInt(int8(log64u(uint64(auxIntToInt64(r.nums[3])))))
	case 183:
		return int8ToAuxInt(auxIntToInt8(r.nums[0]) + 1)
	case 184:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) << uint64(auxIntToInt8(r.nums[0])))
	case 185:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) << uint64(auxIntToInt8(r.nums[0])))
	case 186:
		return int64ToAuxInt(int64(auxIntToInt32(r.nums[1])) << uint64(auxIntToInt8(r.nums[0])))
	case 187:
		return int32ToAuxInt(0x7fffffff)
	case 188:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) - int64(auxIntToInt32(r.nums[0])))
	case 189:
		return int32ToAuxInt(-auxIntToInt32(r.nums[0]) - auxIntToInt32(r.nums[1]))
	case 190:
		return valAndOffToAuxInt(makeValAndOff(0, auxIntToInt32(r.nums[1])))
	case 191:
		return valAndOffToAuxInt(makeValAndOff(int32(uint8(auxIntToUint8(r.nums[0]))), auxIntToInt32(r.nums[2])))
	case 192:
		return int32ToAuxInt(auxIntToInt32(r.nums[3]))
	case 193:
		return uint8ToAuxInt(auxIntToUint8(r.nums[1]))
	case 194:
		return float64ToAuxInt(auxIntToFloat64(r.nums[1]))
	case 195:
		return float32ToAuxInt(auxIntToFloat32(r.nums[1]))
	case 196:
		return uint8ToAuxInt(auxIntToUint8(r.nums[2]))
	case 197:
		return uint8ToAuxInt(3)
	case 198:
		return valAndOffToAuxInt(makeValAndOff(int32(uint8(auxIntToUint8(r.nums[0]))), auxIntToInt32(r.nums[1])))
	case 199:
		return uint8ToAuxInt(uint8(auxIntToInt64(r.nums[2])))
	case 200:
		return valAndOffToAuxInt(makeValAndOff(int32(uint8(auxIntToUint8(r.nums[0]))), auxIntToInt32(r.nums[3])))
	case 201:
		return int64ToAuxInt(int64(auxIntToInt32(r.nums[0])) ^ auxIntToInt64(r.nums[1]))
	case 202:
		return int32ToAuxInt(-32)
	case 203:
		return int32ToAuxInt(-64)
	case 204:
		return uint8ToAuxInt(2)
	case 205:
		return uint8ToAuxInt(auxIntToUint8(r.nums[0]) + 2)
	case 206:
		return int64ToAuxInt(64)
	case 207:
		return boolToAuxInt(auxIntToBool(r.nums[0]))
	case 208:
		return uint8ToAuxInt(0)
	case 209:
		return int8ToAuxInt(1)
	case 210:
		return uint8ToAuxInt(1)
	case 211:
		return uint8ToAuxInt(auxIntToUint8(r.nums[0]) + 1)
	case 212:
		return uint8ToAuxInt(13)
	case 213:
		return uint8ToAuxInt(14)
	case 214:
		return int16ToAuxInt(64)
	case 215:
		return int32ToAuxInt(64)
	case 216:
		return int8ToAuxInt(64)
	case 217:
		return int32ToAuxInt(7)
	case 218:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[0]) - 8))
	case 219:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) - auxIntToInt64(r.nums[0])%8)
	case 220:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) % 8)
	case 221:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) / 8)
	case 222:
		return uint8ToAuxInt(4)
	case 223:
		return uint8ToAuxInt(auxIntToUint8(r.nums[0]) + 0)
	case 224:
		return int64ToAuxInt(auxIntToValAndOff(r.nums[2]).Val64())
	case 225:
		return int64ToAuxInt(auxIntToInt64(r.nums[4]))
	case 226:
		return int8ToAuxInt(3)
	case 227:
		return uint8ToAuxInt(auxIntToUint8(r.nums[0]) + 3)
	case 228:
		return valAndOffToAuxInt(makeValAndOff(0, 7))
	case 229:
		return valAndOffToAuxInt(makeValAndOff(0, int32(auxIntToInt64(r.nums[0])-8)))
	case 230:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) - auxIntToInt32(r.nums[1]))
	case 231:
		return int32ToAuxInt(auxIntToInt32(r.nums[2]) << uint64(auxIntToInt32(r.nums[0])))
	case 232:
		return int32ToAuxInt(auxIntToInt32(r.nums[2]) >> uint64(auxIntToInt32(r.nums[0])))
	case 233:
		return int32ToAuxInt(int32(uint32(auxIntToInt32(r.nums[2])) >> uint64(auxIntToInt32(r.nums[0]))))
	case 234:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) + auxIntToInt32(r.nums[2]))
	case 235:
		return int32ToAuxInt(int32(^uint32(auxIntToInt32(r.nums[0]))))
	case 236:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) << (32 - uint32(auxIntToInt32(r.nums[0])&0xff) - uint32(auxIntToInt32(r.nums[0])>>8)) >> (32 - uint32(auxIntToInt32(r.nums[0])>>8)))
	case 237:
		return int32ToAuxInt(int32(uint32(auxIntToInt32(r.nums[1])) << (32 - uint32(auxIntToInt32(r.nums[0])&0xff) - uint32(auxIntToInt32(r.nums[0])>>8)) >> (32 - uint32(auxIntToInt32(r.nums[0])>>8))))
	case 238:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) &^ auxIntToInt32(r.nums[0]))
	case 239:
		return flagConstantToAuxInt(addFlags32(auxIntToInt32(r.nums[1]), auxIntToInt32(r.nums[0])))
	case 240:
		return flagConstantToAuxInt(subFlags32(auxIntToInt32(r.nums[1]), auxIntToInt32(r.nums[0])))
	case 241:
		return flagConstantToAuxInt(subFlags32(0, 1))
	case 242:
		return int32ToAuxInt(b2i32(auxIntToFlagConstant(r.nums[1]).eq()))
	case 243:
		return int32ToAuxInt(b2i32(auxIntToFlagConstant(r.nums[1]).ge()))
	case 244:
		return int32ToAuxInt(b2i32(auxIntToFlagConstant(r.nums[1]).uge()))
	case 245:
		return int32ToAuxInt(b2i32(auxIntToFlagConstant(r.nums[1]).gt()))
	case 246:
		return int32ToAuxInt(b2i32(auxIntToFlagConstant(r.nums[1]).ugt()))
	case 247:
		return int32ToAuxInt(b2i32(auxIntToFlagConstant(r.nums[1]).le()))
	case 248:
		return int32ToAuxInt(b2i32(auxIntToFlagConstant(r.nums[1]).ule()))
	case 249:
		return int32ToAuxInt(b2i32(auxIntToFlagConstant(r.nums[1]).lt()))
	case 250:
		return int32ToAuxInt(b2i32(auxIntToFlagConstant(r.nums[1]).ult()))
	case 251:
		return int32ToAuxInt(int32(uint8(auxIntToInt32(r.nums[1]))))
	case 252:
		return int32ToAuxInt(int32(int8(auxIntToInt32(r.nums[1]))))
	case 253:
		return int32ToAuxInt(int32(uint16(auxIntToInt32(r.nums[1]))))
	case 254:
		return int32ToAuxInt(int32(int16(auxIntToInt32(r.nums[1]))))
	case 255:
		return int32ToAuxInt(int32(uint32(auxIntToInt32(r.nums[2])) << uint64(auxIntToInt32(r.nums[0]))))
	case 256:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[2]))))
	case 257:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[2]) - 1)))
	case 258:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[2]) + 1)))
	case 259:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[2]) / 3)))
	case 260:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[2]) / 5)))
	case 261:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[2]) / 7)))
	case 262:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[2]) / 9)))
	case 263:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) * auxIntToInt32(r.nums[2]))
	case 264:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[1]))))
	case 265:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[1]) - 1)))
	case 266:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[1]) + 1)))
	case 267:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[1]) / 3)))
	case 268:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[1]) / 5)))
	case 269:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[1]) / 7)))
	case 270:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[1]) / 9)))
	case 271:
		return int32ToAuxInt(^(auxIntToInt32(r.nums[1]) << uint64(auxIntToInt32(r.nums[0]))))
	case 272:
		return int32ToAuxInt(int32(auxIntToInt32(r.nums[1])) >> uint64(auxIntToInt32(r.nums[0])))
	case 273:
		return int32ToAuxInt(^int32(uint32(auxIntToInt32(r.nums[1])) >> uint64(auxIntToInt32(r.nums[0]))))
	case 274:
		return int32ToAuxInt(b2i32(auxIntToFlagConstant(r.nums[1]).ne()))
	case 275:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) << uint64(auxIntToInt32(r.nums[0])))
	case 276:
		return int32ToAuxInt((auxIntToInt32(r.nums[0]) - auxIntToInt32(r.nums[1])) | (32-auxIntToInt32(r.nums[0]))<<8)
	case 277:
		return int32ToAuxInt(int32(uint32(auxIntToInt32(r.nums[1])) >> uint64(auxIntToInt32(r.nums[0]))))
	case 278:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) - auxIntToInt32(r.nums[0]))
	case 279:
		return int32ToAuxInt(-auxIntToInt32(r.nums[0]) + auxIntToInt32(r.nums[1]))
	case 280:
		return flagConstantToAuxInt(logicFlags32(auxIntToInt32(r.nums[1]) ^ auxIntToInt32(r.nums[0])))
	case 281:
		return flagConstantToAuxInt(logicFlags32(auxIntToInt32(r.nums[1]) & auxIntToInt32(r.nums[0])))
	case 282:
		return int32ToAuxInt(int32(uint32(auxIntToInt32(r.nums[2]))>>uint64(auxIntToInt32(r.nums[0])) | uint32(auxIntToInt32(r.nums[2]))<<uint64(32-auxIntToInt32(r.nums[0]))))
	case 283:
		return int32ToAuxInt(0xff0000)
	case 284:
		return int32ToAuxInt(int32(auxIntToInt32(r.nums[0])))
	case 285:
		return float64ToAuxInt(float64(auxIntToFloat32(r.nums[0])))
	case 286:
		return float64ToAuxInt(float64(auxIntToFloat64(r.nums[0])))
	case 287:
		return int32ToAuxInt(256)
	case 288:
		return int64ToAuxInt(8 * (128 - auxIntToInt64(r.nums[0])/4))
	case 289:
		return int64ToAuxInt(auxToType(r.aux[0]).Alignment())
	case 290:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[0]) - moveSize(auxToType(r.aux[0]).Alignment(), r.f.Config)))
	case 291:
		return int32ToAuxInt(auxIntToInt32(r.nums[2]) & 15)
	case 292:
		return int32ToAuxInt(-auxIntToInt32(r.nums[2]) & 15)
	case 293:
		return int32ToAuxInt(auxIntToInt32(r.nums[2]) & 7)
	case 294:
		return int32ToAuxInt(-auxIntToInt32(r.nums[2]) & 7)
	case 295:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[2]) + 16))
	case 296:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[2]) + 24))
	case 297:
		return int32ToAuxInt(24)
	case 298:
		return int32ToAuxInt(int32(log32(auxIntToInt32(r.nums[3]))))
	case 299:
		return int32ToAuxInt(int32(uint32(auxIntToInt32(r.nums[2])) / uint32(auxIntToInt32(r.nums[3]))))
	case 300:
		return int32ToAuxInt(auxIntToInt32(r.nums[3]) - 1)
	case 301:
		return int32ToAuxInt(int32(uint32(auxIntToInt32(r.nums[2])) % uint32(auxIntToInt32(r.nums[3]))))
	case 302:
		return int64ToAuxInt(4 * (128 - auxIntToInt64(r.nums[0])/4))
	case 303:
		return int64ToAuxInt(auxIntToInt64(r.nums[2]))
	case 304:
		return int64ToAuxInt(auxIntToInt64(r.nums[3]))
	case 305:
		return int64ToAuxInt(63)
	case 306:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[0])) + auxIntToInt32(r.nums[1]))
	case 307:
		return int64ToAuxInt(-auxIntToInt64(r.nums[0]))
	case 308:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) + auxIntToInt64(r.nums[1]))
	case 309:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) - auxIntToInt64(r.nums[1]))
	case 310:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]))
	case 311:
		return int64ToAuxInt(int64(uint64(auxIntToInt64(r.nums[2])) << uint64(auxIntToInt64(r.nums[0]))))
	case 312:
		return int64ToAuxInt(0xffffffff)
	case 313:
		return int64ToAuxInt(64 - auxIntToInt64(r.nums[0]))
	case 314:
		return int64ToAuxInt(32 - auxIntToInt64(r.nums[0]))
	case 315:
		return int64ToAuxInt(auxIntToInt64(r.nums[2]) >> uint64(auxIntToInt64(r.nums[0])))
	case 316:
		return int64ToAuxInt(int64(uint64(auxIntToInt64(r.nums[2])) >> uint64(auxIntToInt64(r.nums[0]))))
	case 317:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) & auxIntToInt64(r.nums[1]))
	case 318:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) & (1<<32 - 1))
	case 319:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) & (1<<16 - 1))
	case 320:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) & (1<<8 - 1))
	case 321:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[1]), arm64BFWidth(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1]))))
	case 322:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[1]), arm64BFWidth(auxIntToInt64(r.nums[0]), 0)))
	case 323:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToArm64BitField(r.nums[1]).lsb(), min(auxIntToArm64BitField(r.nums[1]).width(), arm64BFWidth(auxIntToInt64(r.nums[0]), 0))))
	case 324:
		return int64ToAuxInt(rotateRight64(auxIntToInt64(r.nums[2]), auxIntToInt64(r.nums[0])))
	case 325:
		return int64ToAuxInt(^auxIntToInt64(r.nums[2]))
	case 326:
		return int64ToAuxInt(^int64(uint64(auxIntToInt64(r.nums[2])) << uint64(auxIntToInt64(r.nums[0]))))
	case 327:
		return int64ToAuxInt(^(auxIntToInt64(r.nums[2]) >> uint64(auxIntToInt64(r.nums[0]))))
	case 328:
		return int64ToAuxInt(^int64(uint64(auxIntToInt64(r.nums[2])) >> uint64(auxIntToInt64(r.nums[0]))))
	case 329:
		return int64ToAuxInt(^rotateRight64(auxIntToInt64(r.nums[2]), auxIntToInt64(r.nums[0])))
	case 330:
		return flagConstantToAuxInt(addFlags32(int32(auxIntToInt64(r.nums[1])), auxIntToInt32(r.nums[0])))
	case 331:
		return flagConstantToAuxInt(addFlags64(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[0])))
	case 332:
		return flagConstantToAuxInt(subFlags32(int32(auxIntToInt64(r.nums[1])), auxIntToInt32(r.nums[0])))
	case 333:
		return flagConstantToAuxInt(subFlags64(0, 1))
	case 334:
		return flagConstantToAuxInt(subFlags64(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[0])))
	case 335:
		return opToAuxInt(auxIntToOp(r.nums[0]))
	case 336:
		return opToAuxInt(arm64Negate(auxIntToOp(r.nums[0])))
	case 337:
		return opToAuxInt(arm64Invert(auxIntToOp(r.nums[0])))
	case 338:
		return opToAuxInt(r.values[4].Op)
	case 339:
		return opToAuxInt(arm64Negate(r.values[4].Op))
	case 340:
		return opToAuxInt(r.values[3].Op)
	case 341:
		return opToAuxInt(arm64Negate(r.values[3].Op))
	case 342:
		return int64ToAuxInt(1)
	case 343:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) / auxIntToInt64(r.nums[2]))
	case 344:
		return int64ToAuxInt(int64(uint32(int32(auxIntToInt64(r.nums[1])) / int32(auxIntToInt64(r.nums[2])))))
	case 345:
		return int64ToAuxInt(b2i(auxIntToFlagConstant(r.nums[1]).eq()))
	case 346:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + int32(auxIntToInt64(r.nums[1])))
	case 347:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[2])) << 3)
	case 348:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[2])) << 2)
	case 349:
		return int64ToAuxInt(b2i(auxIntToFlagConstant(r.nums[1]).ge()))
	case 350:
		return int64ToAuxInt(b2i(auxIntToFlagConstant(r.nums[1]).geNoov()))
	case 351:
		return opToAuxInt(OpARM64NotEqual)
	case 352:
		return int64ToAuxInt(b2i(auxIntToFlagConstant(r.nums[1]).uge()))
	case 353:
		return int64ToAuxInt(b2i(auxIntToFlagConstant(r.nums[1]).gt()))
	case 354:
		return int64ToAuxInt(b2i(auxIntToFlagConstant(r.nums[1]).ugt()))
	case 355:
		return int64ToAuxInt(b2i(auxIntToFlagConstant(r.nums[1]).le()))
	case 356:
		return int64ToAuxInt(b2i(auxIntToFlagConstant(r.nums[1]).ule()))
	case 357:
		return int64ToAuxInt(b2i(auxIntToFlagConstant(r.nums[1]).lt()))
	case 358:
		return int64ToAuxInt(b2i(auxIntToFlagConstant(r.nums[1]).ltNoov()))
	case 359:
		return int64ToAuxInt(b2i(auxIntToFlagConstant(r.nums[1]).ult()))
	case 360:
		return int64ToAuxInt(log64(auxIntToInt64(r.nums[3])))
	case 361:
		return int64ToAuxInt(log64(auxIntToInt64(r.nums[3]) - 1))
	case 362:
		return int64ToAuxInt(log64(auxIntToInt64(r.nums[3]) + 1))
	case 363:
		return int64ToAuxInt(log64(auxIntToInt64(r.nums[3]) / 3))
	case 364:
		return int64ToAuxInt(2)
	case 365:
		return int64ToAuxInt(log64(auxIntToInt64(r.nums[3]) / 5))
	case 366:
		return int64ToAuxInt(log64(auxIntToInt64(r.nums[3]) / 7))
	case 367:
		return int64ToAuxInt(3)
	case 368:
		return int64ToAuxInt(log64(auxIntToInt64(r.nums[3]) / 9))
	case 369:
		return int64ToAuxInt(log64(auxIntToInt64(r.nums[2])))
	case 370:
		return int64ToAuxInt(log64(auxIntToInt64(r.nums[2]) - 1))
	case 371:
		return int64ToAuxInt(log64(auxIntToInt64(r.nums[2]) + 1))
	case 372:
		return int64ToAuxInt(log64(auxIntToInt64(r.nums[2]) / 3))
	case 373:
		return int64ToAuxInt(log64(auxIntToInt64(r.nums[2]) / 5))
	case 374:
		return int64ToAuxInt(log64(auxIntToInt64(r.nums[2]) / 7))
	case 375:
		return int64ToAuxInt(log64(auxIntToInt64(r.nums[2]) / 9))
	case 376:
		return int64ToAuxInt(auxIntToInt64(r.nums[2]) * auxIntToInt64(r.nums[3]))
	case 377:
		return int64ToAuxInt(-auxIntToInt64(r.nums[1]) * auxIntToInt64(r.nums[2]))
	case 378:
		return int64ToAuxInt(int64(uint32(-auxIntToInt64(r.nums[1]) * auxIntToInt64(r.nums[2]))))
	case 379:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) % auxIntToInt64(r.nums[2]))
	case 380:
		return int64ToAuxInt(int64(uint32(int32(auxIntToInt64(r.nums[1])) % int32(auxIntToInt64(r.nums[2])))))
	case 381:
		return int64ToAuxInt(int64(read8(auxToSym(r.aux[0]), int64(auxIntToInt32(r.nums[0])))))
	case 382:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) & (1<<8 - 1))
	case 383:
		return int64ToAuxInt(int64(uint8(auxIntToInt64(r.nums[1]))))
	case 384:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[1]), 8-auxIntToInt64(r.nums[1])))
	case 385:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[1]), 8))
	case 386:
		return arm64BitFieldToAuxInt(auxIntToArm64BitField(r.nums[1]))
	case 387:
		return int64ToAuxInt(int64(int8(auxIntToInt64(r.nums[1]))))
	case 388:
		return int64ToAuxInt(int64(read16(auxToSym(r.aux[0]), int64(auxIntToInt32(r.nums[0])), r.f.Config.ctxt.Arch.ByteOrder)))
	case 389:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[2])) << 1)
	case 390:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) & (1<<16 - 1))
	case 391:
		return int64ToAuxInt(int64(uint16(auxIntToInt64(r.nums[1]))))
	case 392:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[1]), 16-auxIntToInt64(r.nums[1])))
	case 393:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[1]), 16))
	case 394:
		return int64ToAuxInt(int64(int16(auxIntToInt64(r.nums[1]))))
	case 395:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) & (1<<32 - 1))
	case 396:
		return int64ToAuxInt(int64(uint32(auxIntToInt64(r.nums[1]))))
	case 397:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[1]), 32-auxIntToInt64(r.nums[1])))
	case 398:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[1]), 32))
	case 399:
		return int64ToAuxInt(int64(int32(auxIntToInt64(r.nums[1]))))
	case 400:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) * auxIntToInt64(r.nums[2]))
	case 401:
		return int64ToAuxInt(int64(uint32(auxIntToInt64(r.nums[1]) * auxIntToInt64(r.nums[2]))))
	case 402:
		return int64ToAuxInt(^int64(uint64(auxIntToInt64(r.nums[1])) << uint64(auxIntToInt64(r.nums[0]))))
	case 403:
		return int64ToAuxInt(^(auxIntToInt64(r.nums[1]) >> uint64(auxIntToInt64(r.nums[0]))))
	case 404:
		return int64ToAuxInt(^int64(uint64(auxIntToInt64(r.nums[1])) >> uint64(auxIntToInt64(r.nums[0]))))
	case 405:
		return int64ToAuxInt(^rotateRight64(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[0])))
	case 406:
		return int64ToAuxInt(-int64(uint64(auxIntToInt64(r.nums[1])) << uint64(auxIntToInt64(r.nums[0]))))
	case 407:
		return int64ToAuxInt(-(auxIntToInt64(r.nums[1]) >> uint64(auxIntToInt64(r.nums[0]))))
	case 408:
		return int64ToAuxInt(-int64(uint64(auxIntToInt64(r.nums[1])) >> uint64(auxIntToInt64(r.nums[0]))))
	case 409:
		return int64ToAuxInt(b2i(auxIntToFlagConstant(r.nums[1]).ne()))
	case 410:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) | auxIntToInt64(r.nums[1]))
	case 411:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[0]), log64(auxIntToInt64(r.nums[3])+1)))
	case 412:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[3])-auxIntToInt64(r.nums[0]), 64-auxIntToInt64(r.nums[3])))
	case 413:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[0])-auxIntToInt64(r.nums[3]), 64-auxIntToInt64(r.nums[0])))
	case 414:
		return int64ToAuxInt(auxIntToInt64(r.nums[2]) & 63)
	case 415:
		return int64ToAuxInt(auxIntToInt64(r.nums[2]) & 31)
	case 416:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToArm64BitField(r.nums[0]).lsb()-auxIntToInt64(r.nums[1]), auxIntToArm64BitField(r.nums[0]).width()))
	case 417:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[1])-auxIntToArm64BitField(r.nums[0]).lsb(), auxIntToArm64BitField(r.nums[0]).width()-(auxIntToInt64(r.nums[1])-auxIntToArm64BitField(r.nums[0]).lsb())))
	case 418:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) << uint64(auxIntToInt64(r.nums[0])))
	case 419:
		return int64ToAuxInt(^(1<<uint(auxIntToInt64(r.nums[0])) - 1))
	case 420:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[0]), min(32, 64-auxIntToInt64(r.nums[0]))))
	case 421:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[0]), min(16, 64-auxIntToInt64(r.nums[0]))))
	case 422:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[0]), min(8, 64-auxIntToInt64(r.nums[0]))))
	case 423:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[0]), arm64BFWidth(auxIntToInt64(r.nums[1]), 0)))
	case 424:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToArm64BitField(r.nums[1]).lsb()+auxIntToInt64(r.nums[0]), auxIntToArm64BitField(r.nums[1]).width()))
	case 425:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) >> uint64(auxIntToInt64(r.nums[0])))
	case 426:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[1])-auxIntToInt64(r.nums[0]), 64-auxIntToInt64(r.nums[1])))
	case 427:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[0])-auxIntToInt64(r.nums[1]), 64-auxIntToInt64(r.nums[0])))
	case 428:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[0]), 32-auxIntToInt64(r.nums[0])))
	case 429:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[0]), 16-auxIntToInt64(r.nums[0])))
	case 430:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[0]), 8-auxIntToInt64(r.nums[0])))
	case 431:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToArm64BitField(r.nums[1]).lsb()-auxIntToInt64(r.nums[0]), auxIntToArm64BitField(r.nums[1]).width()))
	case 432:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[0])-auxIntToArm64BitField(r.nums[1]).lsb(), auxIntToArm64BitField(r.nums[1]).lsb()+auxIntToArm64BitField(r.nums[1]).width()-auxIntToInt64(r.nums[0])))
	case 433:
		return int64ToAuxInt(int64(uint64(auxIntToInt64(r.nums[1])) >> uint64(auxIntToInt64(r.nums[0]))))
	case 434:
		return int64ToAuxInt(1<<uint(64-auxIntToInt64(r.nums[0])) - 1)
	case 435:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[0]), arm64BFWidth(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[0]))))
	case 436:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToArm64BitField(r.nums[1]).lsb()+auxIntToInt64(r.nums[0]), auxIntToArm64BitField(r.nums[1]).width()-auxIntToInt64(r.nums[0])))
	case 437:
		return int64ToAuxInt(1<<uint(auxIntToArm64BitField(r.nums[1]).width()) - 1)
	case 438:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) - auxIntToInt64(r.nums[0]))
	case 439:
		return int64ToAuxInt(-auxIntToInt64(r.nums[0]) - auxIntToInt64(r.nums[1]))
	case 440:
		return int64ToAuxInt(-auxIntToInt64(r.nums[0]) + auxIntToInt64(r.nums[1]))
	case 441:
		return flagConstantToAuxInt(logicFlags32(int32(auxIntToInt64(r.nums[1])) & auxIntToInt32(r.nums[0])))
	case 442:
		return flagConstantToAuxInt(logicFlags64(auxIntToInt64(r.nums[1]) & auxIntToInt64(r.nums[0])))
	case 443:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToArm64BitField(r.nums[0]).lsb()+auxIntToInt64(r.nums[1]), auxIntToArm64BitField(r.nums[0]).width()-auxIntToInt64(r.nums[1])))
	case 444:
		return arm64BitFieldToAuxInt(auxIntToArm64BitField(r.nums[0]))
	case 445:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToArm64BitField(r.nums[0]).lsb(), min(auxIntToArm64BitField(r.nums[0]).width(), 32-auxIntToArm64BitField(r.nums[0]).lsb())))
	case 446:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToArm64BitField(r.nums[0]).lsb(), min(auxIntToArm64BitField(r.nums[0]).width(), 16-auxIntToArm64BitField(r.nums[0]).lsb())))
	case 447:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToArm64BitField(r.nums[0]).lsb(), min(auxIntToArm64BitField(r.nums[0]).width(), 8-auxIntToArm64BitField(r.nums[0]).lsb())))
	case 448:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToArm64BitField(r.nums[0]).lsb()+auxIntToInt64(r.nums[1]), auxIntToArm64BitField(r.nums[0]).width()))
	case 449:
		return int64ToAuxInt(1<<uint(auxIntToArm64BitField(r.nums[0]).width()) - 1)
	case 450:
		return arm64BitFieldToAuxInt(armBFAuxInt(auxIntToInt64(r.nums[1])-auxIntToArm64BitField(r.nums[0]).lsb(), auxIntToArm64BitField(r.nums[0]).lsb()+auxIntToArm64BitField(r.nums[0]).width()-auxIntToInt64(r.nums[1])))
	case 451:
		return int64ToAuxInt(int64(uint64(auxIntToInt64(r.nums[1])) / uint64(auxIntToInt64(r.nums[2]))))
	case 452:
		return int64ToAuxInt(int64(uint32(auxIntToInt64(r.nums[1])) / uint32(auxIntToInt64(r.nums[2]))))
	case 453:
		return int64ToAuxInt(auxIntToInt64(r.nums[2]) - 1)
	case 454:
		return int64ToAuxInt(int64(uint64(auxIntToInt64(r.nums[1])) % uint64(auxIntToInt64(r.nums[2]))))
	case 455:
		return int64ToAuxInt(int64(uint32(auxIntToInt64(r.nums[1])) % uint32(auxIntToInt64(r.nums[2]))))
	case 456:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) ^ auxIntToInt64(r.nums[1]))
	case 457:
		return int64ToAuxInt(32)
	case 458:
		return int64ToAuxInt(48)
	case 459:
		return int64ToAuxInt(56)
	case 460:
		return int64ToAuxInt(int64(auxIntToInt16(r.nums[0])))
	case 461:
		return int64ToAuxInt(int64(auxIntToInt32(r.nums[0])))
	case 462:
		return int64ToAuxInt(int64(auxIntToInt64(r.nums[0])))
	case 463:
		return int64ToAuxInt(int64(auxIntToInt8(r.nums[0])))
	case 464:
		return int64ToAuxInt(b2i(auxIntToBool(r.nums[0])))
	case 465:
		return int64ToAuxInt(0x10000)
	case 466:
		return int64ToAuxInt(0x100)
	case 467:
		return opToAuxInt(OpARM64LessThanU)
	case 468:
		return int32ToAuxInt(5)
	case 469:
		return int32ToAuxInt(6)
	case 470:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[0]) - 16))
	case 471:
		return int64ToAuxInt(0xe)
	case 472:
		return int64ToAuxInt(auxIntToInt64(r.nums[2]) & 15)
	case 473:
		return int64ToAuxInt(-auxIntToInt64(r.nums[2]) & 15)
	case 474:
		return int64ToAuxInt(16)
	case 475:
		return int64ToAuxInt(auxIntToInt64(r.nums[2]) & 7)
	case 476:
		return int64ToAuxInt(-auxIntToInt64(r.nums[2]) & 7)
	case 477:
		return int64ToAuxInt(7)
	case 478:
		return int64ToAuxInt(int64(ntz64(auxIntToInt64(r.nums[1]))))
	case 479:
		return int64ToAuxInt(int64(ntz64(int64(uint32(auxIntToInt32(r.nums[1]))))))
	case 480:
		return int64ToAuxInt(31)
	case 481:
		return int64ToAuxInt(int64(ntz64(int64(uint32(auxIntToInt64(r.nums[1]))))))
	case 482:
		return int64ToAuxInt(^3)
	case 483:
		return int64ToAuxInt(0xff)
	case 484:
		return int64ToAuxInt(int64(b2i(auxIntToBool(r.nums[0]))))
	case 485:
		return int64ToAuxInt(1 << 16)
	case 486:
		return int64ToAuxInt(1 << 8)
	case 487:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[0])) + int32(auxIntToInt32(r.nums[1])))
	case 488:
		return int64ToAuxInt(auxIntToInt64(r.nums[2]) << auxIntToInt64(r.nums[0]))
	case 489:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + int32(auxIntToInt32(r.nums[1])))
	case 490:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) + (7+auxIntToInt64(r.nums[1]))<<6)
	case 491:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) & 0xff)
	case 492:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) + (15+auxIntToInt64(r.nums[1]))<<6)
	case 493:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) + (31+auxIntToInt64(r.nums[1]))<<6)
	case 494:
		return int64ToAuxInt(^(auxIntToInt64(r.nums[0]) | auxIntToInt64(r.nums[1])))
	case 495:
		return int64ToAuxInt(auxIntToInt64(r.nums[3]) - auxIntToInt64(r.nums[1]))
	case 496:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) + 1)
	case 497:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) - auxIntToInt64(r.nums[1]) + ((64-auxIntToInt64(r.nums[1]))-1)<<6)
	case 498:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) + 31<<6)
	case 499:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) + 15<<6)
	case 500:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) + 7<<6)
	case 501:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) - auxIntToInt64(r.nums[3]))
	case 502:
		return int64ToAuxInt((((512 << 1) + (1 << 12)) << 5) + 2)
	case 503:
		return int32ToAuxInt(^3)
	case 504:
		return int32ToAuxInt(0xff)
	case 505:
		return int32ToAuxInt(int32(auxIntToInt32(r.nums[0]) + auxIntToInt32(r.nums[1])))
	case 506:
		return int32ToAuxInt(int32(log32u(uint32(auxIntToInt32(r.nums[1])))))
	case 507:
		return int32ToAuxInt(^(auxIntToInt32(r.nums[0]) | auxIntToInt32(r.nums[1])))
	case 508:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) << uint32(auxIntToInt32(r.nums[0])))
	case 509:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) >> uint32(auxIntToInt32(r.nums[0])))
	case 510:
		return int32ToAuxInt(int32(uint32(auxIntToInt32(r.nums[1])) >> uint32(auxIntToInt32(r.nums[0]))))
	case 511:
		return int32ToAuxInt(12)
	case 512:
		return int32ToAuxInt(int32(auxToType(r.aux[0]).Alignment()))
	case 513:
		return int32ToAuxInt(-auxIntToInt32(r.nums[2]) & 31)
	case 514:
		return int32ToAuxInt(auxIntToInt32(r.nums[2]) & 63)
	case 515:
		return int32ToAuxInt(-auxIntToInt32(r.nums[2]) & 63)
	case 516:
		return int32ToAuxInt(int32(32 - log32u(uint32(auxIntToInt32(r.nums[2])))))
	case 517:
		return int32ToAuxInt(int32((int64(uint32(auxIntToInt32(r.nums[2]))) * int64(uint32(auxIntToInt32(r.nums[3])))) >> 32))
	case 518:
		return int32ToAuxInt(auxIntToInt32(r.nums[2]) % auxIntToInt32(r.nums[3]))
	case 519:
		return int32ToAuxInt(int32(log32u(uint32(auxIntToInt32(r.nums[2])))))
	case 520:
		return int32ToAuxInt(int32(uint32(auxIntToInt32(r.nums[2])) * uint32(auxIntToInt32(r.nums[3]))))
	case 521:
		return int32ToAuxInt(auxIntToInt32(r.nums[2]) / auxIntToInt32(r.nums[3]))
	case 522:
		return int64ToAuxInt(16 * (128 - auxIntToInt64(r.nums[0])/8))
	case 523:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) - moveSize(auxToType(r.aux[0]).Alignment(), r.f.Config))
	case 524:
		return int64ToAuxInt(-auxIntToInt64(r.nums[2]) & 31)
	case 525:
		return int64ToAuxInt(-auxIntToInt64(r.nums[2]) & 63)
	case 526:
		return int64ToAuxInt(auxIntToInt64(r.nums[3]) - 1)
	case 527:
		return int64ToAuxInt(auxIntToInt64(r.nums[2]) % auxIntToInt64(r.nums[3]))
	case 528:
		return int64ToAuxInt(int64(uint64(auxIntToInt64(r.nums[2])) % uint64(auxIntToInt64(r.nums[3]))))
	case 529:
		return int64ToAuxInt(auxIntToInt64(r.nums[2]) / auxIntToInt64(r.nums[3]))
	case 530:
		return int64ToAuxInt(int64(uint64(auxIntToInt64(r.nums[2])) / uint64(auxIntToInt64(r.nums[3]))))
	case 531:
		return int64ToAuxInt(8 * (128 - auxIntToInt64(r.nums[0])/8))
	case 532:
		return int32ToAuxInt(auxIntToInt32(r.nums[3]) + 4)
	case 533:
		return int64ToAuxInt(0xFFF0)
	case 534:
		return int64ToAuxInt(0x00F0)
	case 535:
		return int64ToAuxInt(0xFFE0)
	case 536:
		return int64ToAuxInt(0x00E0)
	case 537:
		return int64ToAuxInt(0xFFC0)
	case 538:
		return int64ToAuxInt(0x00C0)
	case 539:
		return int64ToAuxInt(0xFFF8)
	case 540:
		return int64ToAuxInt(8)
	case 541:
		return int64ToAuxInt(0x00F8)
	case 542:
		return int64ToAuxInt(int64(auxIntToInt32(r.nums[2])))
	case 543:
		return int64ToAuxInt(int64(auxIntToInt32(r.nums[1])))
	case 544:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[0]) + int64(auxIntToInt32(r.nums[1]))))
	case 545:
		return int64ToAuxInt(encodePPC64RotateMask(auxIntToInt64(r.nums[2]), auxIntToInt64(r.nums[1]), 32))
	case 546:
		return int64ToAuxInt(encodePPC64RotateMask(0, auxIntToInt64(r.nums[1]), 32))
	case 547:
		return int64ToAuxInt(mergePPC64AndSrwi(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[2])))
	case 548:
		return int64ToAuxInt(mergePPC64AndSrdi(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[2])))
	case 549:
		return int64ToAuxInt(mergePPC64AndSldi(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[2])))
	case 550:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) & auxIntToInt64(r.nums[2]))
	case 551:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) & 0xFF)
	case 552:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) &^ auxIntToInt64(r.nums[2]))
	case 553:
		return int64ToAuxInt(encodePPC64RotateMask(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[0]), 32))
	case 554:
		return int64ToAuxInt(encodePPC64RotateMask(0, auxIntToInt64(r.nums[0]), 32))
	case 555:
		return int64ToAuxInt(mergePPC64AndSrwi(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1])))
	case 556:
		return int64ToAuxInt(mergePPC64AndSrdi(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1])))
	case 557:
		return int64ToAuxInt(mergePPC64AndSldi(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1])))
	case 558:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) & 0xFF)
	case 559:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) & 0xFFFF)
	case 560:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) & 0xFFFFFFFF)
	case 561:
		return int64ToAuxInt(mergePPC64AndRlwinm(uint32(auxIntToInt64(r.nums[0])), auxIntToInt64(r.nums[1])))
	case 562:
		return int64ToAuxInt(mergePPC64ClrlsldiSrw(int64(auxIntToInt32(r.nums[0])), auxIntToInt64(r.nums[1])))
	case 563:
		return int64ToAuxInt(mergePPC64ClrlsldiSrd(int64(auxIntToInt32(r.nums[0])), auxIntToInt64(r.nums[1])))
	case 564:
		return int64ToAuxInt(mergePPC64ClrlsldiRlwinm(auxIntToInt32(r.nums[0]), auxIntToInt64(r.nums[1])))
	case 565:
		return float64ToAuxInt(math.Abs(auxIntToFloat64(r.nums[1])))
	case 566:
		return float64ToAuxInt(math.Ceil(auxIntToFloat64(r.nums[1])))
	case 567:
		return float64ToAuxInt(math.Floor(auxIntToFloat64(r.nums[1])))
	case 568:
		return float64ToAuxInt(math.Sqrt(auxIntToFloat64(r.nums[1])))
	case 569:
		return float64ToAuxInt(math.Trunc(auxIntToFloat64(r.nums[1])))
	case 570:
		return int32ToAuxInt(auxIntToInt32(r.nums[5]))
	case 571:
		return int32ToAuxInt(auxIntToInt32(r.nums[4]))
	case 572:
		return int32ToAuxInt(auxIntToInt32(r.nums[4]) + 4)
	case 573:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + 1)
	case 574:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) - 1)
	case 575:
		return int64ToAuxInt(int64(math.Float64bits(auxIntToFloat64(r.nums[1]))))
	case 576:
		return int64ToAuxInt(mergePPC64AndSrwi(0xFF, auxIntToInt64(r.nums[1])))
	case 577:
		return int64ToAuxInt(mergePPC64AndRlwinm(0xFF, auxIntToInt64(r.nums[1])))
	case 578:
		return int64ToAuxInt(mergePPC64AndRlwinm(0xFFFF, auxIntToInt64(r.nums[1])))
	case 579:
		return int64ToAuxInt(mergePPC64MovwzregRlwinm(auxIntToInt64(r.nums[1])))
	case 580:
		return float64ToAuxInt(math.Float64frombits(uint64(auxIntToInt64(r.nums[1]))))
	case 581:
		return int64ToAuxInt(^(auxIntToInt64(r.nums[1]) | auxIntToInt64(r.nums[2])))
	case 582:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) | ^auxIntToInt64(r.nums[2]))
	case 583:
		return int64ToAuxInt(mergePPC64RlwinmAnd(auxIntToInt64(r.nums[0]), 0xFFFF))
	case 584:
		return int64ToAuxInt(mergePPC64RlwinmAnd(auxIntToInt64(r.nums[0]), uint32(auxIntToInt64(r.nums[1]))))
	case 585:
		return int64ToAuxInt(encodePPC64RotateMask(auxIntToInt64(r.nums[0]), rotateLeft32(auxIntToInt64(r.nums[2]), auxIntToInt64(r.nums[0])), 32))
	case 586:
		return int64ToAuxInt(encodePPC64RotateMask(auxIntToInt64(r.nums[0]), rotateLeft32(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[0])), 32))
	case 587:
		return int64ToAuxInt(auxIntToInt64(r.nums[2])&63 | (auxIntToInt64(r.nums[2]) >> 6 & 1 * 63))
	case 588:
		return int64ToAuxInt(mergePPC64SldiSrw(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1])))
	case 589:
		return int64ToAuxInt(mergePPC64SldiRlwinm(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1])))
	case 590:
		return int32ToAuxInt(newPPC64ShiftAuxInt(auxIntToInt64(r.nums[0]), 56, 63, 64))
	case 591:
		return int32ToAuxInt(newPPC64ShiftAuxInt(auxIntToInt64(r.nums[0]), 48, 63, 64))
	case 592:
		return int32ToAuxInt(newPPC64ShiftAuxInt(auxIntToInt64(r.nums[0]), 32, 63, 64))
	case 593:
		return int32ToAuxInt(newPPC64ShiftAuxInt(auxIntToInt64(r.nums[0]), 64-getPPC64ShiftMaskLength(auxIntToInt64(r.nums[1])), 63, 64))
	case 594:
		return int32ToAuxInt(newPPC64ShiftAuxInt(auxIntToInt64(r.nums[0]), 64-getPPC64ShiftMaskLength(auxIntToInt64(r.nums[2])), 63, 64))
	case 595:
		return int64ToAuxInt(auxIntToInt64(r.nums[2])&31 | (auxIntToInt64(r.nums[2]) >> 5 & 1 * 31))
	case 596:
		return int32ToAuxInt(newPPC64ShiftAuxInt(auxIntToInt64(r.nums[0]), 24, 31, 32))
	case 597:
		return int32ToAuxInt(newPPC64ShiftAuxInt(auxIntToInt64(r.nums[0]), 16, 31, 32))
	case 598:
		return int32ToAuxInt(newPPC64ShiftAuxInt(auxIntToInt64(r.nums[0]), 32-getPPC64ShiftMaskLength(auxIntToInt64(r.nums[1])), 31, 32))
	case 599:
		return int32ToAuxInt(newPPC64ShiftAuxInt(auxIntToInt64(r.nums[0]), 32-getPPC64ShiftMaskLength(auxIntToInt64(r.nums[2])), 31, 32))
	case 600:
		return int64ToAuxInt(mergePPC64AndSrwi(auxIntToInt64(r.nums[1])>>uint(auxIntToInt64(r.nums[0])), auxIntToInt64(r.nums[0])))
	case 601:
		return int64ToAuxInt(mergePPC64AndSrwi(auxIntToInt64(r.nums[2])>>uint(auxIntToInt64(r.nums[0])), auxIntToInt64(r.nums[0])))
	case 602:
		return int64ToAuxInt(-auxIntToInt64(r.nums[2]))
	case 603:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) ^ auxIntToInt64(r.nums[2]))
	case 604:
		return int64ToAuxInt(15)
	case 605:
		return int64ToAuxInt(encodePPC64RotateMask(0, auxIntToInt64(r.nums[1]), 64))
	case 606:
		return int64ToAuxInt(encodePPC64RotateMask(0, auxIntToInt64(r.nums[0]), 64))
	case 607:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) ^ 0x4)
	case 608:
		return int64ToAuxInt(mergePPC64RLDICLandSRDconst(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1])))
	case 609:
		return int64ToAuxInt(convertPPC64RldiclAndccconst(auxIntToInt64(r.nums[0])))
	case 610:
		return int64ToAuxInt(0b00_0000_0001)
	case 611:
		return int64ToAuxInt(0b00_1000_0000)
	case 612:
		return int64ToAuxInt(0b00_1111_1110)
	case 613:
		return int64ToAuxInt(0b00_0111_1111)
	case 614:
		return int64ToAuxInt(0b00_1100_0000)
	case 615:
		return int64ToAuxInt(0b00_0000_0011)
	case 616:
		return int64ToAuxInt(0b00_0011_1111)
	case 617:
		return int64ToAuxInt(0b00_1111_1100)
	case 618:
		return int64ToAuxInt(int64(int32(-auxIntToInt64(r.nums[1]))))
	case 619:
		return int64ToAuxInt((auxIntToInt64(r.nums[1]) & 0b11_0000_0000) | int64(bits.Reverse8(uint8(auxIntToInt64(r.nums[1])))&0b1111_1111))
	case 620:
		return int64ToAuxInt((auxIntToInt64(r.nums[1]) & 0b11_1111_0000) | int64(bits.Reverse8(uint8(auxIntToInt64(r.nums[1])))&0b0000_1111))
	case 621:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) << uint32(auxIntToInt64(r.nums[0])))
	case 622:
		return int64ToAuxInt(b2i(int64(auxIntToInt64(r.nums[1])) < int64(auxIntToInt64(r.nums[0]))))
	case 623:
		return int64ToAuxInt(b2i(uint64(auxIntToInt64(r.nums[1])) < uint64(auxIntToInt64(r.nums[0]))))
	case 624:
		return int64ToAuxInt(int64(auxIntToInt64(r.nums[1])) >> uint32(auxIntToInt64(r.nums[0])))
	case 625:
		return int64ToAuxInt(int64(uint64(auxIntToInt64(r.nums[1])) >> uint32(auxIntToInt64(r.nums[0]))))
	case 626:
		return int64ToAuxInt(56 - auxIntToInt64(r.nums[0]))
	case 627:
		return int64ToAuxInt(48 - auxIntToInt64(r.nums[0]))
	case 628:
		return int64ToAuxInt(56 + auxIntToInt64(r.nums[0]))
	case 629:
		return int64ToAuxInt(48 + auxIntToInt64(r.nums[0]))
	case 630:
		return int64ToAuxInt(32 + auxIntToInt64(r.nums[0]))
	case 631:
		return int32ToAuxInt(-1 << 8)
	case 632:
		return int64ToAuxInt(3 << 3)
	case 633:
		return int8ToAuxInt(6)
	case 634:
		return uint8ToAuxInt(32)
	case 635:
		return valAndOffToAuxInt(makeValAndOff(int32(auxIntToInt64(r.nums[0])), 0))
	case 636:
		return valAndOffToAuxInt(makeValAndOff(int32(auxIntToInt64(r.nums[0]))-256, 256))
	case 637:
		return valAndOffToAuxInt(makeValAndOff(256, 0))
	case 638:
		return valAndOffToAuxInt(makeValAndOff(int32(auxIntToInt64(r.nums[0]))-512, 512))
	case 639:
		return valAndOffToAuxInt(makeValAndOff(256, 256))
	case 640:
		return valAndOffToAuxInt(makeValAndOff(int32(auxIntToInt64(r.nums[0]))-768, 768))
	case 641:
		return valAndOffToAuxInt(makeValAndOff(256, 512))
	case 642:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) % 256)
	case 643:
		return int64ToAuxInt((auxIntToInt64(r.nums[0]) / 256) * 256)
	case 644:
		return int8ToAuxInt(4)
	case 645:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) - 8)
	case 646:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) - 16)
	case 647:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) - 24)
	case 648:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) - 4)
	case 649:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) - 12)
	case 650:
		return uint8ToAuxInt(uint8(log32(auxIntToInt32(r.nums[0]) & (auxIntToInt32(r.nums[0]) - 1))))
	case 651:
		return uint8ToAuxInt(uint8(log32(auxIntToInt32(r.nums[0]) &^ (auxIntToInt32(r.nums[0]) - 1))))
	case 652:
		return uint8ToAuxInt(uint8(log32(auxIntToInt32(r.nums[0]) + (auxIntToInt32(r.nums[0]) &^ (auxIntToInt32(r.nums[0]) - 1)))))
	case 653:
		return uint8ToAuxInt(uint8(log32(-auxIntToInt32(r.nums[0]) &^ (-auxIntToInt32(r.nums[0]) - 1))))
	case 654:
		return uint8ToAuxInt(uint8(log32(-auxIntToInt32(r.nums[0]) + (-auxIntToInt32(r.nums[0]) &^ (-auxIntToInt32(r.nums[0]) - 1)))))
	case 655:
		return int64ToAuxInt(int64(auxIntToInt32(r.nums[0]) * int32(auxIntToInt64(r.nums[1]))))
	case 656:
		return float64ToAuxInt(math.Float64frombits(uint64(auxIntToInt64(r.nums[2]))))
	case 657:
		return uint8ToAuxInt(-auxToS390xRotateParams(r.aux[0]).Amount & 63)
	case 658:
		return uint8ToAuxInt(auxToS390xRotateParams(r.aux[0]).Amount)
	case 659:
		return uint8ToAuxInt(uint8(auxIntToInt64(r.nums[2]) & 31))
	case 660:
		return uint8ToAuxInt(uint8(auxIntToInt64(r.nums[2]) & 63))
	case 661:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[3]) & 63))
	case 662:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) >> uint64(auxIntToUint8(r.nums[0])))
	case 663:
		return uint8ToAuxInt(31)
	case 664:
		return int64ToAuxInt(int64(int32(auxIntToInt64(r.nums[1]))) >> uint64(auxIntToUint8(r.nums[0])))
	case 665:
		return int32ToAuxInt(-int32(auxIntToInt32(r.nums[0])))
	case 666:
		return uint8ToAuxInt(8)
	case 667:
		return uint8ToAuxInt(16)
	case 668:
		return int16ToAuxInt(-1)
	case 669:
		return int64ToAuxInt(auxIntToInt64(r.nums[2]) + int64(auxIntToInt16(r.nums[1])))
	case 670:
		return int64ToAuxInt(auxIntToInt64(r.nums[2]) - auxIntToInt64(r.nums[3]))
	case 671:
		return uint8ToAuxInt(63)
	case 672:
		return int8ToAuxInt(5)
	case 673:
		return int32ToAuxInt((int32(auxIntToInt64(r.nums[0])) / 256) * 256)
	case 674:
		return uint8ToAuxInt(uint8(auxIntToInt32(r.nums[1])))
	case 675:
		return int8ToAuxInt(127)
	case 676:
		return int8ToAuxInt(-128)
	case 677:
		return uint8ToAuxInt(255)
	case 678:
		return int8ToAuxInt(int8(auxIntToInt64(r.nums[1])))
	case 679:
		return uint8ToAuxInt(uint8(auxIntToInt64(r.nums[1])))
	case 680:
		return uint8ToAuxInt(auxIntToUint8(r.nums[0]))
	case 681:
		return int64ToAuxInt(0x100000000)
	case 682:
		return int64ToAuxInt(4)
	case 683:
		return int64ToAuxInt(auxIntToInt64(r.nums[0]) - 8)
	case 684:
		return float64ToAuxInt(auxIntToFloat64(r.nums[1]) + auxIntToFloat64(r.nums[2]))
	case 685:
		return float64ToAuxInt(auxIntToFloat64(r.nums[1]) * auxIntToFloat64(r.nums[2]))
	case 686:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) + auxIntToInt64(r.nums[2]))
	case 687:
		return int64ToAuxInt(int64(read64(auxToSym(r.aux[1]), auxIntToInt64(r.nums[0])+int64(auxIntToInt32(r.nums[1])), r.f.Config.ctxt.Arch.ByteOrder)))
	case 688:
		return int64ToAuxInt(int64(int16(read16(auxToSym(r.aux[1]), auxIntToInt64(r.nums[0])+int64(auxIntToInt32(r.nums[1])), r.f.Config.ctxt.Arch.ByteOrder))))
	case 689:
		return int64ToAuxInt(int64(read16(auxToSym(r.aux[1]), auxIntToInt64(r.nums[0])+int64(auxIntToInt32(r.nums[1])), r.f.Config.ctxt.Arch.ByteOrder)))
	case 690:
		return int64ToAuxInt(int64(int32(read32(auxToSym(r.aux[1]), auxIntToInt64(r.nums[0])+int64(auxIntToInt32(r.nums[1])), r.f.Config.ctxt.Arch.ByteOrder))))
	case 691:
		return int64ToAuxInt(int64(read32(auxToSym(r.aux[1]), auxIntToInt64(r.nums[0])+int64(auxIntToInt32(r.nums[1])), r.f.Config.ctxt.Arch.ByteOrder)))
	case 692:
		return int64ToAuxInt(int64(int8(read8(auxToSym(r.aux[1]), auxIntToInt64(r.nums[0])+int64(auxIntToInt32(r.nums[1]))))))
	case 693:
		return int64ToAuxInt(int64(read8(auxToSym(r.aux[1]), auxIntToInt64(r.nums[0])+int64(auxIntToInt32(r.nums[1])))))
	case 694:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) << uint64(auxIntToInt64(r.nums[2])))
	case 695:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) >> uint64(auxIntToInt64(r.nums[2])))
	case 696:
		return int64ToAuxInt(int64(uint64(auxIntToInt64(r.nums[1])) >> uint64(auxIntToInt64(r.nums[2]))))
	case 697:
		return int64ToAuxInt(24)
	case 698:
		return int64ToAuxInt(0xffff)
	case 699:
		return int64ToAuxInt(r.types[1].Elem().Size() * auxIntToInt64(r.nums[0]))
	case 700:
		return int64ToAuxInt(r.f.Config.PtrSize)
	case 701:
		return int64ToAuxInt(2 * r.f.Config.PtrSize)
	case 702:
		return int64ToAuxInt(r.types[1].FieldOff(int(auxIntToInt64(r.nums[0]))))
	case 703:
		return int32ToAuxInt(auxIntToInt32(r.nums[0]) + 4)
	case 704:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[0]) >> 32))
	case 705:
		return int32ToAuxInt(int32(auxIntToInt64(r.nums[2]) & 31))
	case 706:
		return int32ToAuxInt(int32(32 - auxIntToInt64(r.nums[2])&31))
	case 707:
		return int32ToAuxInt(int32(auxIntToInt32(r.nums[2]) & 31))
	case 708:
		return int32ToAuxInt(int32(32 - auxIntToInt32(r.nums[2])&31))
	case 709:
		return int32ToAuxInt(int32(auxIntToInt16(r.nums[2]) & 31))
	case 710:
		return int32ToAuxInt(int32(32 - auxIntToInt16(r.nums[2])&31))
	case 711:
		return int32ToAuxInt(int32(auxIntToInt8(r.nums[2]) & 31))
	case 712:
		return int32ToAuxInt(int32(32 - auxIntToInt8(r.nums[2])&31))
	case 713:
		return int16ToAuxInt(auxIntToInt16(r.nums[6]) - 1)
	case 714:
		return int16ToAuxInt(int16(udivisible16(auxIntToInt16(r.nums[6])).m))
	case 715:
		return int16ToAuxInt(int16(16 - udivisible16(auxIntToInt16(r.nums[6])).k))
	case 716:
		return int16ToAuxInt(int16(udivisible16(auxIntToInt16(r.nums[6])).max))
	case 717:
		return int16ToAuxInt(int16(sdivisible16(auxIntToInt16(r.nums[6])).m))
	case 718:
		return int16ToAuxInt(int16(sdivisible16(auxIntToInt16(r.nums[6])).a))
	case 719:
		return int16ToAuxInt(int16(16 - sdivisible16(auxIntToInt16(r.nums[6])).k))
	case 720:
		return int16ToAuxInt(int16(sdivisible16(auxIntToInt16(r.nums[6])).max))
	case 721:
		return int32ToAuxInt(auxIntToInt32(r.nums[6]) - 1)
	case 722:
		return int32ToAuxInt(int32(udivisible32(auxIntToInt32(r.nums[6])).m))
	case 723:
		return int32ToAuxInt(int32(32 - udivisible32(auxIntToInt32(r.nums[6])).k))
	case 724:
		return int32ToAuxInt(int32(udivisible32(auxIntToInt32(r.nums[6])).max))
	case 725:
		return int32ToAuxInt(int32(sdivisible32(auxIntToInt32(r.nums[6])).m))
	case 726:
		return int32ToAuxInt(int32(sdivisible32(auxIntToInt32(r.nums[6])).a))
	case 727:
		return int32ToAuxInt(int32(32 - sdivisible32(auxIntToInt32(r.nums[6])).k))
	case 728:
		return int32ToAuxInt(int32(sdivisible32(auxIntToInt32(r.nums[6])).max))
	case 729:
		return int64ToAuxInt(auxIntToInt64(r.nums[6]) - 1)
	case 730:
		return int64ToAuxInt(int64(udivisible64(auxIntToInt64(r.nums[6])).m))
	case 731:
		return int64ToAuxInt(int64(64 - udivisible64(auxIntToInt64(r.nums[6])).k))
	case 732:
		return int64ToAuxInt(int64(udivisible64(auxIntToInt64(r.nums[6])).max))
	case 733:
		return int64ToAuxInt(int64(sdivisible64(auxIntToInt64(r.nums[6])).m))
	case 734:
		return int64ToAuxInt(int64(sdivisible64(auxIntToInt64(r.nums[6])).a))
	case 735:
		return int64ToAuxInt(int64(64 - sdivisible64(auxIntToInt64(r.nums[6])).k))
	case 736:
		return int64ToAuxInt(int64(sdivisible64(auxIntToInt64(r.nums[6])).max))
	case 737:
		return int8ToAuxInt(auxIntToInt8(r.nums[6]) - 1)
	case 738:
		return int8ToAuxInt(int8(udivisible8(auxIntToInt8(r.nums[6])).m))
	case 739:
		return int8ToAuxInt(int8(8 - udivisible8(auxIntToInt8(r.nums[6])).k))
	case 740:
		return int8ToAuxInt(int8(udivisible8(auxIntToInt8(r.nums[6])).max))
	case 741:
		return int8ToAuxInt(int8(sdivisible8(auxIntToInt8(r.nums[6])).m))
	case 742:
		return int8ToAuxInt(int8(sdivisible8(auxIntToInt8(r.nums[6])).a))
	case 743:
		return int8ToAuxInt(int8(8 - sdivisible8(auxIntToInt8(r.nums[6])).k))
	case 744:
		return int8ToAuxInt(int8(sdivisible8(auxIntToInt8(r.nums[6])).max))
	case 745:
		return int64ToAuxInt(int64(16 - log16(auxIntToInt16(r.nums[2]))))
	case 746:
		return int64ToAuxInt(int64(log16(auxIntToInt16(r.nums[2]))))
	case 747:
		return int32ToAuxInt(int32(smagic16(auxIntToInt16(r.nums[2])).m))
	case 748:
		return int64ToAuxInt(16 + smagic16(auxIntToInt16(r.nums[2])).s)
	case 749:
		return int64ToAuxInt(int64(1<<16 + umagic16(auxIntToInt16(r.nums[2])).m))
	case 750:
		return int64ToAuxInt(16 + umagic16(auxIntToInt16(r.nums[2])).s)
	case 751:
		return int32ToAuxInt(int32(1<<15 + umagic16(auxIntToInt16(r.nums[2])).m/2))
	case 752:
		return int64ToAuxInt(16 + umagic16(auxIntToInt16(r.nums[2])).s - 1)
	case 753:
		return int32ToAuxInt(int32(1<<15 + (umagic16(auxIntToInt16(r.nums[2])).m+1)/2))
	case 754:
		return int64ToAuxInt(16 + umagic16(auxIntToInt16(r.nums[2])).s - 2)
	case 755:
		return int32ToAuxInt(int32(umagic16(auxIntToInt16(r.nums[2])).m))
	case 756:
		return int64ToAuxInt(int64(32 - log32(auxIntToInt32(r.nums[2]))))
	case 757:
		return int64ToAuxInt(int64(log32(auxIntToInt32(r.nums[2]))))
	case 758:
		return int64ToAuxInt(int64(smagic32(auxIntToInt32(r.nums[2])).m))
	case 759:
		return int64ToAuxInt(32 + smagic32(auxIntToInt32(r.nums[2])).s)
	case 760:
		return int32ToAuxInt(int32(smagic32(auxIntToInt32(r.nums[2])).m / 2))
	case 761:
		return int64ToAuxInt(smagic32(auxIntToInt32(r.nums[2])).s - 1)
	case 762:
		return int32ToAuxInt(int32(smagic32(auxIntToInt32(r.nums[2])).m))
	case 763:
		return int64ToAuxInt(smagic32(auxIntToInt32(r.nums[2])).s)
	case 764:
		return int64ToAuxInt(int64(1<<31 + umagic32(auxIntToInt32(r.nums[2])).m/2))
	case 765:
		return int64ToAuxInt(32 + umagic32(auxIntToInt32(r.nums[2])).s - 1)
	case 766:
		return int32ToAuxInt(int32(1<<31 + umagic32(auxIntToInt32(r.nums[2])).m/2))
	case 767:
		return int64ToAuxInt(umagic32(auxIntToInt32(r.nums[2])).s - 1)
	case 768:
		return int64ToAuxInt(int64(1<<31 + (umagic32(auxIntToInt32(r.nums[2])).m+1)/2))
	case 769:
		return int64ToAuxInt(32 + umagic32(auxIntToInt32(r.nums[2])).s - 2)
	case 770:
		return int32ToAuxInt(int32(1<<31 + (umagic32(auxIntToInt32(r.nums[2])).m+1)/2))
	case 771:
		return int64ToAuxInt(umagic32(auxIntToInt32(r.nums[2])).s - 2)
	case 772:
		return int64ToAuxInt(int64(umagic32(auxIntToInt32(r.nums[2])).m))
	case 773:
		return int32ToAuxInt(int32(umagic32(auxIntToInt32(r.nums[2])).m))
	case 774:
		return int64ToAuxInt(int64(64 - log64(auxIntToInt64(r.nums[2]))))
	case 775:
		return int64ToAuxInt(int64(log64(auxIntToInt64(r.nums[2]))))
	case 776:
		return int64ToAuxInt(int64(smagic64(auxIntToInt64(r.nums[2])).m / 2))
	case 777:
		return int64ToAuxInt(smagic64(auxIntToInt64(r.nums[2])).s - 1)
	case 778:
		return int64ToAuxInt(int64(smagic64(auxIntToInt64(r.nums[2])).m))
	case 779:
		return int64ToAuxInt(smagic64(auxIntToInt64(r.nums[2])).s)
	case 780:
		return int64ToAuxInt(int64(1<<63 + umagic64(auxIntToInt64(r.nums[2])).m/2))
	case 781:
		return int64ToAuxInt(umagic64(auxIntToInt64(r.nums[2])).s - 1)
	case 782:
		return int64ToAuxInt(int64(1<<63 + (umagic64(auxIntToInt64(r.nums[2])).m+1)/2))
	case 783:
		return int64ToAuxInt(umagic64(auxIntToInt64(r.nums[2])).s - 2)
	case 784:
		return int64ToAuxInt(int64(umagic64(auxIntToInt64(r.nums[2])).m))
	case 785:
		return int64ToAuxInt(int64(8 - log8(auxIntToInt8(r.nums[2]))))
	case 786:
		return int64ToAuxInt(int64(log8(auxIntToInt8(r.nums[2]))))
	case 787:
		return int32ToAuxInt(int32(smagic8(auxIntToInt8(r.nums[2])).m))
	case 788:
		return int64ToAuxInt(8 + smagic8(auxIntToInt8(r.nums[2])).s)
	case 789:
		return int32ToAuxInt(int32(1<<8 + umagic8(auxIntToInt8(r.nums[2])).m))
	case 790:
		return int64ToAuxInt(8 + umagic8(auxIntToInt8(r.nums[2])).s)
	case 791:
		return int16ToAuxInt(auxIntToInt16(r.nums[1]) + auxIntToInt16(r.nums[3]))
	case 792:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) + auxIntToInt32(r.nums[3]))
	case 793:
		return float32ToAuxInt(auxIntToFloat32(r.nums[1]) + auxIntToFloat32(r.nums[2]))
	case 794:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) + auxIntToInt64(r.nums[3]))
	case 795:
		return int64ToAuxInt(bitsAdd64(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[2]), auxIntToInt64(r.nums[3])).sum)
	case 796:
		return int64ToAuxInt(bitsAdd64(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[2]), auxIntToInt64(r.nums[3])).carry)
	case 797:
		return int8ToAuxInt(-1)
	case 798:
		return int8ToAuxInt(auxIntToInt8(r.nums[1]) + auxIntToInt8(r.nums[3]))
	case 799:
		return int16ToAuxInt(auxIntToInt16(r.nums[1]) & auxIntToInt16(r.nums[3]))
	case 800:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) & auxIntToInt32(r.nums[3]))
	case 801:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) & auxIntToInt64(r.nums[3]))
	case 802:
		return int8ToAuxInt(auxIntToInt8(r.nums[1]) & auxIntToInt8(r.nums[3]))
	case 803:
		return int64ToAuxInt(auxIntToInt64(r.nums[6]) - auxIntToInt64(r.nums[3]))
	case 804:
		return int32ToAuxInt(auxIntToInt32(r.nums[6]) - auxIntToInt32(r.nums[3]))
	case 805:
		return int16ToAuxInt(auxIntToInt16(r.nums[3]))
	case 806:
		return int16ToAuxInt(auxIntToInt16(r.nums[6]) - auxIntToInt16(r.nums[3]))
	case 807:
		return int8ToAuxInt(auxIntToInt8(r.nums[3]))
	case 808:
		return int8ToAuxInt(auxIntToInt8(r.nums[6]) - auxIntToInt8(r.nums[3]))
	case 809:
		return int64ToAuxInt(auxIntToInt64(r.nums[3]) + 1)
	case 810:
		return int64ToAuxInt(auxIntToInt64(r.nums[6]) - auxIntToInt64(r.nums[3]) - 1)
	case 811:
		return int32ToAuxInt(auxIntToInt32(r.nums[3]) + 1)
	case 812:
		return int32ToAuxInt(auxIntToInt32(r.nums[6]) - auxIntToInt32(r.nums[3]) - 1)
	case 813:
		return int16ToAuxInt(auxIntToInt16(r.nums[3]) + 1)
	case 814:
		return int16ToAuxInt(auxIntToInt16(r.nums[6]) - auxIntToInt16(r.nums[3]) - 1)
	case 815:
		return int8ToAuxInt(auxIntToInt8(r.nums[3]) + 1)
	case 816:
		return int8ToAuxInt(auxIntToInt8(r.nums[6]) - auxIntToInt8(r.nums[3]) - 1)
	case 817:
		return int64ToAuxInt(auxIntToInt64(r.nums[4]) ^ auxIntToInt64(r.nums[6]))
	case 818:
		return int32ToAuxInt(auxIntToInt32(r.nums[4]) ^ auxIntToInt32(r.nums[6]))
	case 819:
		return int16ToAuxInt(auxIntToInt16(r.nums[4]) ^ auxIntToInt16(r.nums[6]))
	case 820:
		return int8ToAuxInt(auxIntToInt8(r.nums[4]) ^ auxIntToInt8(r.nums[6]))
	case 821:
		return int64ToAuxInt(int64(bits.Len16(uint16(auxIntToInt16(r.nums[1])))))
	case 822:
		return int32ToAuxInt(int32(bits.Len16(uint16(auxIntToInt16(r.nums[1])))))
	case 823:
		return int64ToAuxInt(int64(bits.Len32(uint32(auxIntToInt32(r.nums[1])))))
	case 824:
		return int32ToAuxInt(int32(bits.Len32(uint32(auxIntToInt32(r.nums[1])))))
	case 825:
		return int64ToAuxInt(int64(bits.Len64(uint64(auxIntToInt64(r.nums[1])))))
	case 826:
		return int32ToAuxInt(int32(bits.Len64(uint64(auxIntToInt64(r.nums[1])))))
	case 827:
		return int64ToAuxInt(int64(bits.Len8(uint8(auxIntToInt8(r.nums[1])))))
	case 828:
		return int32ToAuxInt(int32(bits.Len8(uint8(auxIntToInt8(r.nums[1])))))
	case 829:
		return int32ToAuxInt(int32(len(auxToString(r.aux[0]))))
	case 830:
		return int64ToAuxInt(int64(len(auxToString(r.aux[0]))))
	case 831:
		return int32ToAuxInt(int32(ntz16(auxIntToInt16(r.nums[1]))))
	case 832:
		return int64ToAuxInt(int64(ntz16(auxIntToInt16(r.nums[1]))))
	case 833:
		return int32ToAuxInt(int32(ntz32(auxIntToInt32(r.nums[1]))))
	case 834:
		return int64ToAuxInt(int64(ntz32(auxIntToInt32(r.nums[1]))))
	case 835:
		return int32ToAuxInt(int32(ntz64(auxIntToInt64(r.nums[1]))))
	case 836:
		return int32ToAuxInt(int32(ntz8(auxIntToInt8(r.nums[1]))))
	case 837:
		return int64ToAuxInt(int64(ntz8(auxIntToInt8(r.nums[1]))))
	case 838:
		return int32ToAuxInt(int32(auxIntToFloat32(r.nums[1])))
	case 839:
		return int64ToAuxInt(int64(auxIntToFloat32(r.nums[1])))
	case 840:
		return float64ToAuxInt(float64(auxIntToFloat32(r.nums[1])))
	case 841:
		return float32ToAuxInt(float32(auxIntToInt32(r.nums[1])))
	case 842:
		return float64ToAuxInt(float64(auxIntToInt32(r.nums[1])))
	case 843:
		return int32ToAuxInt(int32(auxIntToFloat64(r.nums[1])))
	case 844:
		return float32ToAuxInt(float32(auxIntToFloat64(r.nums[1])))
	case 845:
		return int64ToAuxInt(int64(auxIntToFloat64(r.nums[1])))
	case 846:
		return float32ToAuxInt(float32(auxIntToInt64(r.nums[1])))
	case 847:
		return float64ToAuxInt(float64(auxIntToInt64(r.nums[1])))
	case 848:
		return int16ToAuxInt(auxIntToInt16(r.nums[1]) / auxIntToInt16(r.nums[2]))
	case 849:
		return int16ToAuxInt(-auxIntToInt16(r.nums[2]))
	case 850:
		return int16ToAuxInt(int16(uint16(auxIntToInt16(r.nums[1])) / uint16(auxIntToInt16(r.nums[2]))))
	case 851:
		return int64ToAuxInt(log16u(uint16(auxIntToInt16(r.nums[2]))))
	case 852:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) / auxIntToInt32(r.nums[2]))
	case 853:
		return int32ToAuxInt(-auxIntToInt32(r.nums[2]))
	case 854:
		return float32ToAuxInt(auxIntToFloat32(r.nums[1]) / auxIntToFloat32(r.nums[2]))
	case 855:
		return float32ToAuxInt(1 / auxIntToFloat32(r.nums[2]))
	case 856:
		return int32ToAuxInt(int32(uint32(auxIntToInt32(r.nums[1])) / uint32(auxIntToInt32(r.nums[2]))))
	case 857:
		return int64ToAuxInt(log32u(uint32(auxIntToInt32(r.nums[2]))))
	case 858:
		return float64ToAuxInt(auxIntToFloat64(r.nums[1]) / auxIntToFloat64(r.nums[2]))
	case 859:
		return float64ToAuxInt(1 / auxIntToFloat64(r.nums[2]))
	case 860:
		return int64ToAuxInt(log64u(uint64(auxIntToInt64(r.nums[2]))))
	case 861:
		return int8ToAuxInt(auxIntToInt8(r.nums[1]) / auxIntToInt8(r.nums[2]))
	case 862:
		return int8ToAuxInt(-auxIntToInt8(r.nums[2]))
	case 863:
		return int8ToAuxInt(int8(uint8(auxIntToInt8(r.nums[1])) / uint8(auxIntToInt8(r.nums[2]))))
	case 864:
		return int64ToAuxInt(log8u(uint8(auxIntToInt8(r.nums[2]))))
	case 865:
		return int16ToAuxInt(auxIntToInt16(r.nums[1]) - auxIntToInt16(r.nums[3]))
	case 866:
		return boolToAuxInt(auxIntToInt16(r.nums[1]) == auxIntToInt16(r.nums[2]))
	case 867:
		return int32ToAuxInt(int32(uint16(auxIntToInt16(r.nums[4]))))
	case 868:
		return int32ToAuxInt(int32(auxIntToInt16(r.nums[4])))
	case 869:
		return int16ToAuxInt(auxIntToInt16(r.nums[4]))
	case 870:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) - auxIntToInt32(r.nums[3]))
	case 871:
		return boolToAuxInt(auxIntToInt32(r.nums[1]) == auxIntToInt32(r.nums[2]))
	case 872:
		return boolToAuxInt(auxIntToFloat32(r.nums[1]) == auxIntToFloat32(r.nums[2]))
	case 873:
		return boolToAuxInt(auxIntToInt64(r.nums[1]) == auxIntToInt64(r.nums[2]))
	case 874:
		return boolToAuxInt(auxIntToFloat64(r.nums[1]) == auxIntToFloat64(r.nums[2]))
	case 875:
		return int8ToAuxInt(auxIntToInt8(r.nums[1]) - auxIntToInt8(r.nums[3]))
	case 876:
		return boolToAuxInt(auxIntToInt8(r.nums[1]) == auxIntToInt8(r.nums[2]))
	case 877:
		return int32ToAuxInt(int32(uint8(auxIntToInt8(r.nums[4]))))
	case 878:
		return int32ToAuxInt(int32(auxIntToInt8(r.nums[4])))
	case 879:
		return int8ToAuxInt(auxIntToInt8(r.nums[4]))
	case 880:
		return boolToAuxInt(auxIntToBool(r.nums[1]) == auxIntToBool(r.nums[2]))
	case 881:
		return boolToAuxInt(auxToSym(r.aux[1]) == auxToSym(r.aux[2]))
	case 882:
		return boolToAuxInt(auxToSym(r.aux[1]) == auxToSym(r.aux[3]) && auxIntToInt64(r.nums[2]) == 0)
	case 883:
		return boolToAuxInt(auxToSym(r.aux[3]) == auxToSym(r.aux[4]) && auxIntToInt64(r.nums[1]) == auxIntToInt64(r.nums[2]))
	case 884:
		return boolToAuxInt(auxIntToInt64(r.nums[1]) == 0)
	case 885:
		return boolToAuxInt(auxToSym(r.aux[3]) == auxToSym(r.aux[2]))
	case 886:
		return boolToAuxInt(0 <= auxIntToInt32(r.nums[1]) && auxIntToInt32(r.nums[1]) < auxIntToInt32(r.nums[2]))
	case 887:
		return boolToAuxInt(0 <= auxIntToInt64(r.nums[1]) && auxIntToInt64(r.nums[1]) < auxIntToInt64(r.nums[2]))
	case 888:
		return boolToAuxInt(auxIntToInt32(r.nums[1]) != 0)
	case 889:
		return boolToAuxInt(auxIntToInt64(r.nums[1]) != 0)
	case 890:
		return boolToAuxInt(0 <= auxIntToInt32(r.nums[1]) && auxIntToInt32(r.nums[1]) <= auxIntToInt32(r.nums[2]))
	case 891:
		return boolToAuxInt(0 <= auxIntToInt64(r.nums[1]) && auxIntToInt64(r.nums[1]) <= auxIntToInt64(r.nums[2]))
	case 892:
		return boolToAuxInt(auxIntToInt16(r.nums[1]) <= auxIntToInt16(r.nums[2]))
	case 893:
		return boolToAuxInt(uint16(auxIntToInt16(r.nums[1])) <= uint16(auxIntToInt16(r.nums[2])))
	case 894:
		return boolToAuxInt(auxIntToInt32(r.nums[1]) <= auxIntToInt32(r.nums[2]))
	case 895:
		return boolToAuxInt(auxIntToFloat32(r.nums[1]) <= auxIntToFloat32(r.nums[2]))
	case 896:
		return boolToAuxInt(uint32(auxIntToInt32(r.nums[1])) <= uint32(auxIntToInt32(r.nums[2])))
	case 897:
		return boolToAuxInt(auxIntToInt64(r.nums[1]) <= auxIntToInt64(r.nums[2]))
	case 898:
		return boolToAuxInt(auxIntToFloat64(r.nums[1]) <= auxIntToFloat64(r.nums[2]))
	case 899:
		return boolToAuxInt(uint64(auxIntToInt64(r.nums[1])) <= uint64(auxIntToInt64(r.nums[2])))
	case 900:
		return boolToAuxInt(auxIntToInt8(r.nums[1]) <= auxIntToInt8(r.nums[2]))
	case 901:
		return boolToAuxInt(uint8(auxIntToInt8(r.nums[1])) <= uint8(auxIntToInt8(r.nums[2])))
	case 902:
		return boolToAuxInt(auxIntToInt16(r.nums[1]) < auxIntToInt16(r.nums[2]))
	case 903:
		return int16ToAuxInt(math.MinInt16)
	case 904:
		return int16ToAuxInt(math.MaxInt16)
	case 905:
		return boolToAuxInt(uint16(auxIntToInt16(r.nums[1])) < uint16(auxIntToInt16(r.nums[2])))
	case 906:
		return boolToAuxInt(auxIntToInt32(r.nums[1]) < auxIntToInt32(r.nums[2]))
	case 907:
		return int32ToAuxInt(math.MinInt32)
	case 908:
		return int32ToAuxInt(math.MaxInt32)
	case 909:
		return boolToAuxInt(auxIntToFloat32(r.nums[1]) < auxIntToFloat32(r.nums[2]))
	case 910:
		return boolToAuxInt(uint32(auxIntToInt32(r.nums[1])) < uint32(auxIntToInt32(r.nums[2])))
	case 911:
		return boolToAuxInt(auxIntToInt64(r.nums[1]) < auxIntToInt64(r.nums[2]))
	case 912:
		return int64ToAuxInt(math.MinInt64)
	case 913:
		return int64ToAuxInt(math.MaxInt64)
	case 914:
		return boolToAuxInt(auxIntToFloat64(r.nums[1]) < auxIntToFloat64(r.nums[2]))
	case 915:
		return boolToAuxInt(uint64(auxIntToInt64(r.nums[1])) < uint64(auxIntToInt64(r.nums[2])))
	case 916:
		return boolToAuxInt(auxIntToInt8(r.nums[1]) < auxIntToInt8(r.nums[2]))
	case 917:
		return int8ToAuxInt(math.MinInt8)
	case 918:
		return int8ToAuxInt(math.MaxInt8)
	case 919:
		return boolToAuxInt(uint8(auxIntToInt8(r.nums[1])) < uint8(auxIntToInt8(r.nums[2])))
	case 920:
		return float64ToAuxInt(math.Float64frombits(uint64(auxIntToInt64(r.nums[4]))))
	case 921:
		return float32ToAuxInt(math.Float32frombits(uint32(auxIntToInt32(r.nums[4]))))
	case 922:
		return int64ToAuxInt(int64(math.Float64bits(auxIntToFloat64(r.nums[4]))))
	case 923:
		return int32ToAuxInt(int32(math.Float32bits(auxIntToFloat32(r.nums[4]))))
	case 924:
		return float32ToAuxInt(0)
	case 925:
		return float64ToAuxInt(0)
	case 926:
		return int8ToAuxInt(int8(read8(auxToSym(r.aux[1]), 0)))
	case 927:
		return int16ToAuxInt(int16(read16(auxToSym(r.aux[1]), 0, r.f.Config.ctxt.Arch.ByteOrder)))
	case 928:
		return int32ToAuxInt(int32(read32(auxToSym(r.aux[1]), 0, r.f.Config.ctxt.Arch.ByteOrder)))
	case 929:
		return int64ToAuxInt(int64(read64(auxToSym(r.aux[1]), 0, r.f.Config.ctxt.Arch.ByteOrder)))
	case 930:
		return int64ToAuxInt(int64(uint16(auxIntToInt16(r.nums[2]))))
	case 931:
		return int64ToAuxInt(int64(uint32(auxIntToInt32(r.nums[2]))))
	case 932:
		return int16ToAuxInt(auxIntToInt16(r.nums[1]) << uint64(auxIntToInt64(r.nums[2])))
	case 933:
		return int64ToAuxInt(auxIntToInt64(r.nums[3]) + auxIntToInt64(r.nums[4]))
	case 934:
		return int16ToAuxInt(int16(-1) << auxIntToInt64(r.nums[3]))
	case 935:
		return int64ToAuxInt(auxIntToInt64(r.nums[4]) - auxIntToInt64(r.nums[5]) + auxIntToInt64(r.nums[6]))
	case 936:
		return int64ToAuxInt(auxIntToInt64(r.nums[5]) - auxIntToInt64(r.nums[6]))
	case 937:
		return int16ToAuxInt(auxIntToInt16(r.nums[3]) << auxIntToInt64(r.nums[6]))
	case 938:
		return int64ToAuxInt(auxIntToInt64(r.nums[6]) - auxIntToInt64(r.nums[5]))
	case 939:
		return int64ToAuxInt(int64(uint8(auxIntToInt8(r.nums[2]))))
	case 940:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) << uint64(auxIntToInt64(r.nums[2])))
	case 941:
		return int32ToAuxInt(int32(-1) << auxIntToInt64(r.nums[3]))
	case 942:
		return int32ToAuxInt(auxIntToInt32(r.nums[3]) << auxIntToInt64(r.nums[6]))
	case 943:
		return int64ToAuxInt(int64(-1) << auxIntToInt64(r.nums[3]))
	case 944:
		return int64ToAuxInt(auxIntToInt64(r.nums[3]) << auxIntToInt64(r.nums[6]))
	case 945:
		return int8ToAuxInt(auxIntToInt8(r.nums[1]) << uint64(auxIntToInt64(r.nums[2])))
	case 946:
		return int8ToAuxInt(int8(-1) << auxIntToInt64(r.nums[3]))
	case 947:
		return int8ToAuxInt(auxIntToInt8(r.nums[3]) << auxIntToInt64(r.nums[6]))
	case 948:
		return int16ToAuxInt(auxIntToInt16(r.nums[1]) % auxIntToInt16(r.nums[2]))
	case 949:
		return int16ToAuxInt(auxIntToInt16(r.nums[2]) - 1)
	case 950:
		return int16ToAuxInt(auxIntToInt16(r.nums[2]))
	case 951:
		return int16ToAuxInt(int16(uint16(auxIntToInt16(r.nums[1])) % uint16(auxIntToInt16(r.nums[2]))))
	case 952:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) % auxIntToInt32(r.nums[2]))
	case 953:
		return int32ToAuxInt(auxIntToInt32(r.nums[2]) - 1)
	case 954:
		return int32ToAuxInt(int32(uint32(auxIntToInt32(r.nums[1])) % uint32(auxIntToInt32(r.nums[2]))))
	case 955:
		return int8ToAuxInt(auxIntToInt8(r.nums[1]) % auxIntToInt8(r.nums[2]))
	case 956:
		return int8ToAuxInt(auxIntToInt8(r.nums[2]) - 1)
	case 957:
		return int8ToAuxInt(auxIntToInt8(r.nums[2]))
	case 958:
		return int8ToAuxInt(int8(uint8(auxIntToInt8(r.nums[1])) % uint8(auxIntToInt8(r.nums[2]))))
	case 959:
		return int64ToAuxInt(auxIntToInt64(r.nums[8]))
	case 960:
		return int64ToAuxInt(auxIntToInt64(r.nums[12]))
	case 961:
		return int64ToAuxInt(auxIntToInt64(r.nums[5]))
	case 962:
		return int64ToAuxInt(auxIntToInt64(r.nums[9]))
	case 963:
		return int64ToAuxInt(auxIntToInt64(r.nums[13]))
	case 964:
		return int64ToAuxInt(auxIntToInt64(r.nums[16]))
	case 965:
		return int64ToAuxInt(auxIntToInt64(r.nums[17]))
	case 966:
		return int16ToAuxInt(-auxIntToInt16(r.nums[1]))
	case 967:
		return int16ToAuxInt(auxIntToInt16(r.nums[1]) * auxIntToInt16(r.nums[3]))
	case 968:
		return int16ToAuxInt(auxIntToInt16(r.nums[1]))
	case 969:
		return int64ToAuxInt(log16(auxIntToInt16(r.nums[2])))
	case 970:
		return int64ToAuxInt(log16(-auxIntToInt16(r.nums[2])))
	case 971:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) * auxIntToInt32(r.nums[3]))
	case 972:
		return int64ToAuxInt(log32(auxIntToInt32(r.nums[2])))
	case 973:
		return int64ToAuxInt(log32(-auxIntToInt32(r.nums[2])))
	case 974:
		return float32ToAuxInt(auxIntToFloat32(r.nums[1]) * auxIntToFloat32(r.nums[2]))
	case 975:
		return int32ToAuxInt(bitsMulU32(auxIntToInt32(r.nums[1]), auxIntToInt32(r.nums[2])).hi)
	case 976:
		return int32ToAuxInt(bitsMulU32(auxIntToInt32(r.nums[1]), auxIntToInt32(r.nums[2])).lo)
	case 977:
		return boolToAuxInt(bitsMulU32(auxIntToInt32(r.nums[1]), auxIntToInt32(r.nums[2])).hi != 0)
	case 978:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) * auxIntToInt64(r.nums[3]))
	case 979:
		return int64ToAuxInt(log64(-auxIntToInt64(r.nums[2])))
	case 980:
		return int64ToAuxInt(bitsMulU64(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[2])).hi)
	case 981:
		return int64ToAuxInt(bitsMulU64(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[2])).lo)
	case 982:
		return boolToAuxInt(bitsMulU64(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[2])).hi != 0)
	case 983:
		return int8ToAuxInt(-auxIntToInt8(r.nums[1]))
	case 984:
		return int8ToAuxInt(auxIntToInt8(r.nums[1]) * auxIntToInt8(r.nums[3]))
	case 985:
		return int8ToAuxInt(auxIntToInt8(r.nums[1]))
	case 986:
		return int64ToAuxInt(log8(auxIntToInt8(r.nums[2])))
	case 987:
		return int64ToAuxInt(log8(-auxIntToInt8(r.nums[2])))
	case 988:
		return int16ToAuxInt(-auxIntToInt16(r.nums[3]))
	case 989:
		return int16ToAuxInt(1)
	case 990:
		return int32ToAuxInt(-auxIntToInt32(r.nums[3]))
	case 991:
		return float32ToAuxInt(-auxIntToFloat32(r.nums[1]))
	case 992:
		return int64ToAuxInt(-auxIntToInt64(r.nums[3]))
	case 993:
		return float64ToAuxInt(-auxIntToFloat64(r.nums[1]))
	case 994:
		return int8ToAuxInt(-auxIntToInt8(r.nums[3]))
	case 995:
		return boolToAuxInt(auxIntToInt16(r.nums[1]) != auxIntToInt16(r.nums[2]))
	case 996:
		return boolToAuxInt(auxIntToInt32(r.nums[1]) != auxIntToInt32(r.nums[2]))
	case 997:
		return boolToAuxInt(auxIntToFloat32(r.nums[1]) != auxIntToFloat32(r.nums[2]))
	case 998:
		return boolToAuxInt(auxIntToInt64(r.nums[1]) != auxIntToInt64(r.nums[2]))
	case 999:
		return boolToAuxInt(auxIntToFloat64(r.nums[1]) != auxIntToFloat64(r.nums[2]))
	case 1000:
		return boolToAuxInt(auxIntToInt8(r.nums[1]) != auxIntToInt8(r.nums[2]))
	case 1001:
		return boolToAuxInt(auxIntToBool(r.nums[1]) != auxIntToBool(r.nums[2]))
	case 1002:
		return boolToAuxInt(auxToSym(r.aux[1]) != auxToSym(r.aux[2]))
	case 1003:
		return boolToAuxInt(auxToSym(r.aux[1]) != auxToSym(r.aux[3]) || auxIntToInt64(r.nums[2]) != 0)
	case 1004:
		return boolToAuxInt(auxToSym(r.aux[3]) != auxToSym(r.aux[4]) || auxIntToInt64(r.nums[1]) != auxIntToInt64(r.nums[2]))
	case 1005:
		return boolToAuxInt(auxToSym(r.aux[3]) != auxToSym(r.aux[2]))
	case 1006:
		return boolToAuxInt(!auxIntToBool(r.nums[1]))
	case 1007:
		return int16ToAuxInt(auxIntToInt16(r.nums[1]) | auxIntToInt16(r.nums[3]))
	case 1008:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) | auxIntToInt32(r.nums[3]))
	case 1009:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) | auxIntToInt64(r.nums[3]))
	case 1010:
		return int8ToAuxInt(auxIntToInt8(r.nums[1]) | auxIntToInt8(r.nums[3]))
	case 1011:
		return int64ToAuxInt(auxIntToInt64(r.nums[3]) - auxIntToInt64(r.nums[6]))
	case 1012:
		return int64ToAuxInt(auxIntToInt64(r.nums[6]))
	case 1013:
		return int32ToAuxInt(auxIntToInt32(r.nums[3]) - auxIntToInt32(r.nums[6]))
	case 1014:
		return int32ToAuxInt(auxIntToInt32(r.nums[6]))
	case 1015:
		return int16ToAuxInt(auxIntToInt16(r.nums[3]) - auxIntToInt16(r.nums[6]))
	case 1016:
		return int16ToAuxInt(auxIntToInt16(r.nums[6]))
	case 1017:
		return int8ToAuxInt(auxIntToInt8(r.nums[3]) - auxIntToInt8(r.nums[6]))
	case 1018:
		return int8ToAuxInt(auxIntToInt8(r.nums[6]))
	case 1019:
		return int64ToAuxInt(auxIntToInt64(r.nums[3]) - auxIntToInt64(r.nums[6]) - 1)
	case 1020:
		return int64ToAuxInt(auxIntToInt64(r.nums[6]) + 1)
	case 1021:
		return int32ToAuxInt(auxIntToInt32(r.nums[3]) - auxIntToInt32(r.nums[6]) - 1)
	case 1022:
		return int32ToAuxInt(auxIntToInt32(r.nums[6]) + 1)
	case 1023:
		return int16ToAuxInt(auxIntToInt16(r.nums[3]) - auxIntToInt16(r.nums[6]) - 1)
	case 1024:
		return int16ToAuxInt(auxIntToInt16(r.nums[6]) + 1)
	case 1025:
		return int8ToAuxInt(auxIntToInt8(r.nums[3]) - auxIntToInt8(r.nums[6]) - 1)
	case 1026:
		return int8ToAuxInt(auxIntToInt8(r.nums[6]) + 1)
	case 1027:
		return int64ToAuxInt(int64(bits.OnesCount16(uint16(auxIntToInt16(r.nums[1])))))
	case 1028:
		return int32ToAuxInt(int32(bits.OnesCount16(uint16(auxIntToInt16(r.nums[1])))))
	case 1029:
		return int64ToAuxInt(int64(bits.OnesCount32(uint32(auxIntToInt32(r.nums[1])))))
	case 1030:
		return int32ToAuxInt(int32(bits.OnesCount32(uint32(auxIntToInt32(r.nums[1])))))
	case 1031:
		return int64ToAuxInt(int64(bits.OnesCount64(uint64(auxIntToInt64(r.nums[1])))))
	case 1032:
		return int32ToAuxInt(int32(bits.OnesCount64(uint64(auxIntToInt64(r.nums[1])))))
	case 1033:
		return int64ToAuxInt(int64(bits.OnesCount8(uint8(auxIntToInt8(r.nums[1])))))
	case 1034:
		return int32ToAuxInt(int32(bits.OnesCount8(uint8(auxIntToInt8(r.nums[1])))))
	case 1035:
		return int32ToAuxInt(int32(r.types[0].Elem().Size()))
	case 1036:
		return int64ToAuxInt(r.types[0].Elem().Size())
	case 1037:
		return float64ToAuxInt(math.RoundToEven(auxIntToFloat64(r.nums[1])))
	case 1038:
		return int16ToAuxInt(int16(uint16(auxIntToInt16(r.nums[1])) >> uint64(auxIntToInt64(r.nums[2]))))
	case 1039:
		return int16ToAuxInt(int16(^uint16(0) >> auxIntToInt64(r.nums[3])))
	case 1040:
		return int16ToAuxInt(auxIntToInt16(r.nums[1]) >> uint64(auxIntToInt64(r.nums[2])))
	case 1041:
		return int32ToAuxInt(int32(uint32(auxIntToInt32(r.nums[1])) >> uint64(auxIntToInt64(r.nums[2]))))
	case 1042:
		return int32ToAuxInt(int32(^uint32(0) >> auxIntToInt64(r.nums[3])))
	case 1043:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) >> uint64(auxIntToInt64(r.nums[2])))
	case 1044:
		return int64ToAuxInt(int64(^uint64(0) >> auxIntToInt64(r.nums[3])))
	case 1045:
		return int8ToAuxInt(int8(uint8(auxIntToInt8(r.nums[1])) >> uint64(auxIntToInt64(r.nums[2]))))
	case 1046:
		return int8ToAuxInt(int8(^uint8(0) >> auxIntToInt64(r.nums[3])))
	case 1047:
		return int8ToAuxInt(auxIntToInt8(r.nums[1]) >> uint64(auxIntToInt64(r.nums[2])))
	case 1048:
		return int64ToAuxInt(int64(auxIntToInt64(r.nums[3])))
	case 1049:
		return int64ToAuxInt(int64(auxIntToInt32(r.nums[3])))
	case 1050:
		return int64ToAuxInt(int64(auxIntToInt64(r.nums[4])))
	case 1051:
		return int64ToAuxInt(int64(auxIntToInt32(r.nums[4])))
	case 1052:
		return int32ToAuxInt(int32(auxIntToInt16(r.nums[1])))
	case 1053:
		return int64ToAuxInt(int64(auxIntToInt16(r.nums[1])))
	case 1054:
		return int16ToAuxInt(int16(auxIntToInt8(r.nums[1])))
	case 1055:
		return int32ToAuxInt(int32(auxIntToInt8(r.nums[1])))
	case 1056:
		return int64ToAuxInt(int64(auxIntToInt8(r.nums[1])))
	case 1057:
		return int8ToAuxInt(int8(read8(auxToSym(r.aux[2]), 0)))
	case 1058:
		return int16ToAuxInt(int16(read16(auxToSym(r.aux[2]), 0, r.f.Config.ctxt.Arch.ByteOrder)))
	case 1059:
		return int32ToAuxInt(int32(read32(auxToSym(r.aux[2]), 0, r.f.Config.ctxt.Arch.ByteOrder)))
	case 1060:
		return int64ToAuxInt(int64(read64(auxToSym(r.aux[2]), 0, r.f.Config.ctxt.Arch.ByteOrder)))
	case 1061:
		return int32ToAuxInt(int32(uint32(read16(auxToSym(r.aux[2]), 0, r.f.Config.ctxt.Arch.ByteOrder)) | (uint32(read8(auxToSym(r.aux[2]), 2)) << 16)))
	case 1062:
		return int32ToAuxInt(int32(uint32(read16(auxToSym(r.aux[1]), 0, r.f.Config.ctxt.Arch.ByteOrder)) | (uint32(read8(auxToSym(r.aux[1]), 2)) << 16)))
	case 1063:
		return int64ToAuxInt(int64(uint64(read32(auxToSym(r.aux[2]), 0, r.f.Config.ctxt.Arch.ByteOrder)) | (uint64(read8(auxToSym(r.aux[2]), 4)) << 32)))
	case 1064:
		return int64ToAuxInt(int64(uint64(read32(auxToSym(r.aux[1]), 0, r.f.Config.ctxt.Arch.ByteOrder)) | (uint64(read8(auxToSym(r.aux[1]), 4)) << 32)))
	case 1065:
		return int64ToAuxInt(int64(uint64(read32(auxToSym(r.aux[2]), 0, r.f.Config.ctxt.Arch.ByteOrder)) | (uint64(read16(auxToSym(r.aux[2]), 4, r.f.Config.ctxt.Arch.ByteOrder)) << 32)))
	case 1066:
		return int64ToAuxInt(int64(uint64(read32(auxToSym(r.aux[1]), 0, r.f.Config.ctxt.Arch.ByteOrder)) | (uint64(read16(auxToSym(r.aux[1]), 4, r.f.Config.ctxt.Arch.ByteOrder)) << 32)))
	case 1067:
		return int64ToAuxInt(int64(uint64(read32(auxToSym(r.aux[2]), 0, r.f.Config.ctxt.Arch.ByteOrder)) | (uint64(read32(auxToSym(r.aux[2]), 3, r.f.Config.ctxt.Arch.ByteOrder)) << 32)))
	case 1068:
		return int64ToAuxInt(int64(uint64(read32(auxToSym(r.aux[1]), 0, r.f.Config.ctxt.Arch.ByteOrder)) | (uint64(read32(auxToSym(r.aux[1]), 3, r.f.Config.ctxt.Arch.ByteOrder)) << 32)))
	case 1069:
		return int64ToAuxInt(auxToType(r.aux[0]).Size())
	case 1070:
		return float32ToAuxInt(auxIntToFloat32(r.nums[1]) - auxIntToFloat32(r.nums[2]))
	case 1071:
		return float64ToAuxInt(auxIntToFloat64(r.nums[1]) - auxIntToFloat64(r.nums[2]))
	case 1072:
		return int8ToAuxInt(int8(auxIntToInt16(r.nums[1])))
	case 1073:
		return int16ToAuxInt(int16(auxIntToInt64(r.nums[1])))
	case 1074:
		return int16ToAuxInt(auxIntToInt16(r.nums[1]) ^ auxIntToInt16(r.nums[3]))
	case 1075:
		return int32ToAuxInt(auxIntToInt32(r.nums[1]) ^ auxIntToInt32(r.nums[3]))
	case 1076:
		return int64ToAuxInt(auxIntToInt64(r.nums[1]) ^ auxIntToInt64(r.nums[3]))
	case 1077:
		return int8ToAuxInt(auxIntToInt8(r.nums[1]) ^ auxIntToInt8(r.nums[3]))
	case 1078:
		return int32ToAuxInt(int32(uint16(auxIntToInt16(r.nums[1]))))
	case 1079:
		return int64ToAuxInt(int64(uint16(auxIntToInt16(r.nums[1]))))
	case 1080:
		return int64ToAuxInt(int64(uint32(auxIntToInt32(r.nums[1]))))
	case 1081:
		return int16ToAuxInt(int16(uint8(auxIntToInt8(r.nums[1]))))
	case 1082:
		return int32ToAuxInt(int32(uint8(auxIntToInt8(r.nums[1]))))
	case 1083:
		return int64ToAuxInt(int64(uint8(auxIntToInt8(r.nums[1]))))
	}
	panic("invalid GoML rule expression")
}
func (r *GoMLRewrite) ruleTest(id uint16) bool {
	switch id {
	case 0:
		return !r.types[2].IsPtr()
	case 1:
		return auxIntToInt32(r.nums[2]) == (3)
	case 2:
		return auxIntToInt32(r.nums[2]) == (2)
	case 3:
		return auxIntToInt32(r.nums[2]) == (1)
	case 4:
		return r.values[1].Op != OpSB && r.values[3].Op != OpSB
	case 5:
		return canMergeLoadClobber(r.values[0], r.values[2], r.values[1]) && clobber(r.values[2])
	case 6:
		return is32Bit(int64(auxIntToInt32(r.nums[0])) + int64(auxIntToInt32(r.nums[1])))
	case 7:
		return auxIntToInt32(r.nums[0]) == 0
	case 8:
		return auxIntToValAndOff(r.nums[0]).canAdd32(auxIntToInt32(r.nums[1]))
	case 9:
		return auxIntToValAndOff(r.nums[0]).canAdd32(auxIntToInt32(r.nums[1])) && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])) && (r.values[2].Op != OpSB || !r.f.Config.ctxt.Flag_shared)
	case 10:
		return is32Bit(int64(auxIntToInt32(r.nums[0])) + int64(auxIntToInt32(r.nums[2])))
	case 11:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[2]))) && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[2])) && (r.values[3].Op != OpSB || !r.f.Config.ctxt.Flag_shared)
	case 12:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[1]))) && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])) && (r.values[2].Op != OpSB || !r.f.Config.ctxt.Flag_shared)
	case 13:
		return auxIntToInt32(r.nums[0]) == -1
	case 14:
		return canonLessThan(r.values[1], r.values[2])
	case 15:
		return canMergeLoad(r.values[0], r.values[1]) && clobber(r.values[1])
	case 16:
		return canMergeLoad(r.values[0], r.values[2]) && clobber(r.values[2])
	case 17:
		return int8(auxIntToInt32(r.nums[1])) == auxIntToInt8(r.nums[0])
	case 18:
		return int8(auxIntToInt32(r.nums[1])) < auxIntToInt8(r.nums[0]) && uint8(auxIntToInt32(r.nums[1])) < uint8(auxIntToInt8(r.nums[0]))
	case 19:
		return int8(auxIntToInt32(r.nums[1])) < auxIntToInt8(r.nums[0]) && uint8(auxIntToInt32(r.nums[1])) > uint8(auxIntToInt8(r.nums[0]))
	case 20:
		return int8(auxIntToInt32(r.nums[1])) > auxIntToInt8(r.nums[0]) && uint8(auxIntToInt32(r.nums[1])) < uint8(auxIntToInt8(r.nums[0]))
	case 21:
		return int8(auxIntToInt32(r.nums[1])) > auxIntToInt8(r.nums[0]) && uint8(auxIntToInt32(r.nums[1])) > uint8(auxIntToInt8(r.nums[0]))
	case 22:
		return 0 <= int8(auxIntToInt32(r.nums[1])) && int8(auxIntToInt32(r.nums[1])) < auxIntToInt8(r.nums[0])
	case 23:
		return auxIntToInt8(r.nums[0]) == (0)
	case 24:
		return r.values[1].Uses == 1
	case 25:
		return r.values[1].Uses == 1 && clobber(r.values[1])
	case 26:
		return auxIntToInt32(r.nums[1]) == auxIntToInt32(r.nums[0])
	case 27:
		return auxIntToInt32(r.nums[1]) < auxIntToInt32(r.nums[0]) && uint32(auxIntToInt32(r.nums[1])) < uint32(auxIntToInt32(r.nums[0]))
	case 28:
		return auxIntToInt32(r.nums[1]) < auxIntToInt32(r.nums[0]) && uint32(auxIntToInt32(r.nums[1])) > uint32(auxIntToInt32(r.nums[0]))
	case 29:
		return auxIntToInt32(r.nums[1]) > auxIntToInt32(r.nums[0]) && uint32(auxIntToInt32(r.nums[1])) < uint32(auxIntToInt32(r.nums[0]))
	case 30:
		return auxIntToInt32(r.nums[1]) > auxIntToInt32(r.nums[0]) && uint32(auxIntToInt32(r.nums[1])) > uint32(auxIntToInt32(r.nums[0]))
	case 31:
		return 0 <= auxIntToInt32(r.nums[0]) && 0 < auxIntToInt32(r.nums[1]) && auxIntToInt32(r.nums[1]) <= 32 && (1<<uint64(32-auxIntToInt32(r.nums[1]))) <= uint64(auxIntToInt32(r.nums[0]))
	case 32:
		return 0 <= auxIntToInt32(r.nums[1]) && auxIntToInt32(r.nums[1]) < auxIntToInt32(r.nums[0])
	case 33:
		return auxIntToInt32(r.nums[0]) == (0)
	case 34:
		return int16(auxIntToInt32(r.nums[1])) == auxIntToInt16(r.nums[0])
	case 35:
		return int16(auxIntToInt32(r.nums[1])) < auxIntToInt16(r.nums[0]) && uint16(auxIntToInt32(r.nums[1])) < uint16(auxIntToInt16(r.nums[0]))
	case 36:
		return int16(auxIntToInt32(r.nums[1])) < auxIntToInt16(r.nums[0]) && uint16(auxIntToInt32(r.nums[1])) > uint16(auxIntToInt16(r.nums[0]))
	case 37:
		return int16(auxIntToInt32(r.nums[1])) > auxIntToInt16(r.nums[0]) && uint16(auxIntToInt32(r.nums[1])) < uint16(auxIntToInt16(r.nums[0]))
	case 38:
		return int16(auxIntToInt32(r.nums[1])) > auxIntToInt16(r.nums[0]) && uint16(auxIntToInt32(r.nums[1])) > uint16(auxIntToInt16(r.nums[0]))
	case 39:
		return 0 <= int16(auxIntToInt32(r.nums[1])) && int16(auxIntToInt32(r.nums[1])) < auxIntToInt16(r.nums[0])
	case 40:
		return auxIntToInt16(r.nums[0]) == (0)
	case 41:
		return r.values[2].Op != OpSB && r.values[3].Op != OpSB
	case 42:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[1]))) && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1]))
	case 43:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[1]))) && r.values[3].Op != OpSB
	case 44:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[1]))) && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])) && r.values[3].Op != OpSB
	case 45:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[2]))) && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[2]))
	case 46:
		return auxToSym(r.aux[0]) == (nil)
	case 47:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[1]))) && r.values[2].Op != OpSB
	case 48:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+2*int64(auxIntToInt32(r.nums[2]))) && r.values[3].Op != OpSB
	case 49:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[1]))) && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])) && r.values[2].Op != OpSB
	case 50:
		return auxToSym(r.aux[2]) == (nil)
	case 51:
		return is32Bit(int64(auxIntToInt32(r.nums[0])) + 2*int64(auxIntToInt32(r.nums[2])))
	case 52:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+4*int64(auxIntToInt32(r.nums[2]))) && r.values[3].Op != OpSB
	case 53:
		return is32Bit(int64(auxIntToInt32(r.nums[0])) + 4*int64(auxIntToInt32(r.nums[2])))
	case 54:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+8*int64(auxIntToInt32(r.nums[2]))) && r.values[3].Op != OpSB
	case 55:
		return auxIntToInt32(r.nums[1])&0x80 == 0
	case 56:
		return auxToSym(r.aux[0]) == auxToSym(r.aux[2]) && auxIntToInt32(r.nums[0]) == auxIntToInt32(r.nums[2]) && isSamePtr(r.values[1], r.values[3])
	case 57:
		return symIsRO(auxToSym(r.aux[0]))
	case 58:
		return canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])) && auxIntToValAndOff(r.nums[0]).canAdd32(auxIntToInt32(r.nums[1])) && (r.values[2].Op != OpSB || !r.f.Config.ctxt.Flag_shared)
	case 59:
		return auxIntToInt32(r.nums[2]) == (auxIntToInt32(r.nums[0]))
	case 60:
		return auxToSym(r.aux[2]) == (auxToSym(r.aux[0]))
	case 61:
		return r.values[2].Uses == 1 && clobber(r.values[2])
	case 62:
		return auxIntToInt32(r.nums[3]) == (auxIntToInt32(r.nums[0]))
	case 63:
		return auxToSym(r.aux[3]) == (auxToSym(r.aux[0]))
	case 64:
		return r.values[2].Uses == 1 && r.values[3].Uses == 1 && clobber(r.values[2], r.values[3])
	case 65:
		return r.f.Config.ctxt.Flag_shared
	case 66:
		return auxIntToInt32(r.nums[1])&0x8000 == 0
	case 67:
		return auxIntToInt32(r.nums[0]) == (-9)
	case 68:
		return auxIntToInt32(r.nums[0]) == (-5)
	case 69:
		return auxIntToInt32(r.nums[0]) == (-3)
	case 70:
		return auxIntToInt32(r.nums[0]) == (-1)
	case 71:
		return auxIntToInt32(r.nums[0]) == (1)
	case 72:
		return auxIntToInt32(r.nums[0]) == (3)
	case 73:
		return auxIntToInt32(r.nums[0]) == (5)
	case 74:
		return auxIntToInt32(r.nums[0]) == (7)
	case 75:
		return auxIntToInt32(r.nums[0]) == (9)
	case 76:
		return auxIntToInt32(r.nums[0]) == (11)
	case 77:
		return auxIntToInt32(r.nums[0]) == (13)
	case 78:
		return auxIntToInt32(r.nums[0]) == (19)
	case 79:
		return auxIntToInt32(r.nums[0]) == (21)
	case 80:
		return auxIntToInt32(r.nums[0]) == (25)
	case 81:
		return auxIntToInt32(r.nums[0]) == (27)
	case 82:
		return auxIntToInt32(r.nums[0]) == (37)
	case 83:
		return auxIntToInt32(r.nums[0]) == (41)
	case 84:
		return auxIntToInt32(r.nums[0]) == (45)
	case 85:
		return auxIntToInt32(r.nums[0]) == (73)
	case 86:
		return auxIntToInt32(r.nums[0]) == (81)
	case 87:
		return isPowerOfTwo(auxIntToInt32(r.nums[0])+1) && auxIntToInt32(r.nums[0]) >= 15
	case 88:
		return isPowerOfTwo(auxIntToInt32(r.nums[0])-1) && auxIntToInt32(r.nums[0]) >= 17
	case 89:
		return isPowerOfTwo(auxIntToInt32(r.nums[0])-2) && auxIntToInt32(r.nums[0]) >= 34
	case 90:
		return isPowerOfTwo(auxIntToInt32(r.nums[0])-4) && auxIntToInt32(r.nums[0]) >= 68
	case 91:
		return isPowerOfTwo(auxIntToInt32(r.nums[0])-8) && auxIntToInt32(r.nums[0]) >= 136
	case 92:
		return auxIntToInt32(r.nums[0])%3 == 0 && isPowerOfTwo(auxIntToInt32(r.nums[0])/3)
	case 93:
		return auxIntToInt32(r.nums[0])%5 == 0 && isPowerOfTwo(auxIntToInt32(r.nums[0])/5)
	case 94:
		return auxIntToInt32(r.nums[0])%9 == 0 && isPowerOfTwo(auxIntToInt32(r.nums[0])/9)
	case 95:
		return auxIntToInt32(r.nums[2]) == (31)
	case 96:
		return auxIntToInt32(r.nums[2])&31 < 8
	case 97:
		return auxIntToInt32(r.nums[1])&31 >= 8
	case 98:
		return auxIntToInt32(r.nums[2])&31 < 16
	case 99:
		return auxIntToInt32(r.nums[1])&31 >= 16
	case 100:
		return (is32BitInt(r.types[0]) || isPtr(r.types[0]))
	case 101:
		return is16BitInt(r.types[0])
	case 102:
		return (r.types[0].IsBoolean() || is8BitInt(r.types[0]))
	case 103:
		return is32BitFloat(r.types[0])
	case 104:
		return is64BitFloat(r.types[0])
	case 105:
		return r.types[0].Elem().HasPointers()
	case 106:
		return !r.types[0].Elem().HasPointers()
	case 107:
		return !shiftIsBounded(r.values[0])
	case 108:
		return shiftIsBounded(r.values[0])
	case 109:
		return uint64(auxIntToInt64(r.nums[2])) < 16
	case 110:
		return uint64(auxIntToInt64(r.nums[1])) >= 16
	case 111:
		return uint64(auxIntToInt64(r.nums[2])) < 32
	case 112:
		return uint64(auxIntToInt64(r.nums[1])) >= 32
	case 113:
		return uint64(auxIntToInt64(r.nums[2])) < 8
	case 114:
		return uint64(auxIntToInt64(r.nums[1])) >= 8
	case 115:
		return auxIntToInt64(r.nums[0]) == (0)
	case 116:
		return auxIntToInt64(r.nums[0]) == (1)
	case 117:
		return auxIntToInt64(r.nums[0]) == (2)
	case 118:
		return auxIntToInt64(r.nums[0]) == (4)
	case 119:
		return auxIntToInt64(r.nums[0]) == (3)
	case 120:
		return auxIntToInt64(r.nums[0]) == (5)
	case 121:
		return auxIntToInt64(r.nums[0]) == (6)
	case 122:
		return auxIntToInt64(r.nums[0]) == (7)
	case 123:
		return auxIntToInt64(r.nums[0]) == (8)
	case 124:
		return auxIntToInt64(r.nums[0]) > 8 && auxIntToInt64(r.nums[0])%4 != 0
	case 125:
		return auxIntToInt64(r.nums[0]) > 8 && auxIntToInt64(r.nums[0]) <= 4*128 && auxIntToInt64(r.nums[0])%4 == 0 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 126:
		return auxIntToInt64(r.nums[0]) > 4*128 && auxIntToInt64(r.nums[0])%4 == 0 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 127:
		return uint64(auxIntToInt64(r.nums[2])) >= 16
	case 128:
		return uint64(auxIntToInt64(r.nums[2])) >= 32
	case 129:
		return uint64(auxIntToInt64(r.nums[2])) >= 8
	case 130:
		return auxToType(r.aux[0]).Size() == 8 && auxToType(r.aux[0]).IsFloat()
	case 131:
		return auxToType(r.aux[0]).Size() == 4 && auxToType(r.aux[0]).IsFloat()
	case 132:
		return auxToType(r.aux[0]).Size() == 4 && !auxToType(r.aux[0]).IsFloat()
	case 133:
		return auxToType(r.aux[0]).Size() == 2
	case 134:
		return auxToType(r.aux[0]).Size() == 1
	case 135:
		return auxIntToInt64(r.nums[0])%4 != 0 && auxIntToInt64(r.nums[0]) > 4
	case 136:
		return auxIntToInt64(r.nums[0]) == (12)
	case 137:
		return auxIntToInt64(r.nums[0]) == (16)
	case 138:
		return auxIntToInt64(r.nums[0]) > 16 && auxIntToInt64(r.nums[0]) <= 4*128 && auxIntToInt64(r.nums[0])%4 == 0
	case 139:
		return auxIntToInt64(r.nums[0]) > 4*128 && auxIntToInt64(r.nums[0])%4 == 0
	case 140:
		return is32Bit(auxIntToInt64(r.nums[2]))
	case 141:
		return auxIntToInt8(r.nums[1]) == (1)
	case 142:
		return auxIntToInt8(r.nums[3]) == (1)
	case 143:
		return auxIntToInt8(r.nums[2]) == (3)
	case 144:
		return auxIntToInt8(r.nums[2]) == (2)
	case 145:
		return ValAndOff(auxIntToValAndOff(r.nums[0])).canAdd32(auxIntToInt32(r.nums[1]))
	case 146:
		return ValAndOff(auxIntToValAndOff(r.nums[0])).canAdd32(auxIntToInt32(r.nums[1])) && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1]))
	case 147:
		return is32Bit(auxIntToInt64(r.nums[2])) && !r.types[2].IsPtr()
	case 148:
		return buildcfg.GOAMD64 >= 3 && r.values[2].Block.Func.useFMA(r.values[0])
	case 149:
		return auxIntToInt32(r.nums[4]) == (1)
	case 150:
		return buildcfg.GOAMD64 >= 3
	case 151:
		return auxIntToInt32(r.nums[2]) == (-1)
	case 152:
		return auxIntToInt32(r.nums[0]) == (0xFF)
	case 153:
		return auxIntToInt32(r.nums[0]) == (0xFFFF)
	case 154:
		return auxIntToInt32(r.nums[3]) == (1)
	case 155:
		return auxIntToInt64(r.nums[3]) == (1)
	case 156:
		return auxIntToInt64(r.nums[4]) == (1)
	case 157:
		return isUnsignedPowerOfTwo(uint64(^auxIntToInt64(r.nums[1]))) && uint64(^auxIntToInt64(r.nums[1])) >= 1<<31
	case 158:
		return auxIntToInt32(r.nums[1]) == (1 << 8)
	case 159:
		return auxIntToInt32(r.nums[1]) == (1 << 16)
	case 160:
		return r.values[1].Uses == 1 && buildcfg.GOAMD64 >= 3
	case 161:
		return (auxIntToInt8(r.nums[0]) + auxIntToInt8(r.nums[1])) < 64
	case 162:
		return auxIntToInt8(r.nums[0]) > 1
	case 163:
		return auxIntToInt8(r.nums[0]) > auxIntToInt8(r.nums[1])
	case 164:
		return (auxIntToInt8(r.nums[0]) + auxIntToInt8(r.nums[1])) < 32
	case 165:
		return auxIntToInt8(r.nums[1]) == (auxIntToInt8(r.nums[0]))
	case 166:
		return auxIntToInt32(r.nums[3]) == (128)
	case 167:
		return r.values[3].Uses == 1
	case 168:
		return auxIntToInt32(r.nums[4]) != 0
	case 169:
		return 0 <= auxIntToInt32(r.nums[0]) && 0 < auxIntToInt8(r.nums[1]) && auxIntToInt8(r.nums[1]) <= 32 && (1<<uint64(32-auxIntToInt8(r.nums[1]))) <= uint64(auxIntToInt32(r.nums[0]))
	case 170:
		return is32Bit(auxIntToInt64(r.nums[1]))
	case 171:
		return auxIntToInt64(r.nums[1]) == auxIntToInt64(r.nums[2])
	case 172:
		return auxIntToInt64(r.nums[1]) < auxIntToInt64(r.nums[2]) && uint64(auxIntToInt64(r.nums[1])) < uint64(auxIntToInt64(r.nums[2]))
	case 173:
		return auxIntToInt64(r.nums[1]) < auxIntToInt64(r.nums[2]) && uint64(auxIntToInt64(r.nums[1])) > uint64(auxIntToInt64(r.nums[2]))
	case 174:
		return auxIntToInt64(r.nums[1]) > auxIntToInt64(r.nums[2]) && uint64(auxIntToInt64(r.nums[1])) < uint64(auxIntToInt64(r.nums[2]))
	case 175:
		return auxIntToInt64(r.nums[1]) > auxIntToInt64(r.nums[2]) && uint64(auxIntToInt64(r.nums[1])) > uint64(auxIntToInt64(r.nums[2]))
	case 176:
		return auxIntToInt64(r.nums[1]) == int64(auxIntToInt32(r.nums[0]))
	case 177:
		return auxIntToInt64(r.nums[1]) < int64(auxIntToInt32(r.nums[0])) && uint64(auxIntToInt64(r.nums[1])) < uint64(int64(auxIntToInt32(r.nums[0])))
	case 178:
		return auxIntToInt64(r.nums[1]) < int64(auxIntToInt32(r.nums[0])) && uint64(auxIntToInt64(r.nums[1])) > uint64(int64(auxIntToInt32(r.nums[0])))
	case 179:
		return auxIntToInt64(r.nums[1]) > int64(auxIntToInt32(r.nums[0])) && uint64(auxIntToInt64(r.nums[1])) < uint64(int64(auxIntToInt32(r.nums[0])))
	case 180:
		return auxIntToInt64(r.nums[1]) > int64(auxIntToInt32(r.nums[0])) && uint64(auxIntToInt64(r.nums[1])) > uint64(int64(auxIntToInt32(r.nums[0])))
	case 181:
		return 0xFF < auxIntToInt32(r.nums[0])
	case 182:
		return 0xFFFF < auxIntToInt32(r.nums[0])
	case 183:
		return 0 <= auxIntToInt32(r.nums[0]) && 0 < auxIntToInt8(r.nums[1]) && auxIntToInt8(r.nums[1]) <= 64 && (1<<uint64(64-auxIntToInt8(r.nums[1]))) <= uint64(auxIntToInt32(r.nums[0]))
	case 184:
		return validVal(auxIntToInt64(r.nums[2]))
	case 185:
		return !r.values[1].rematerializeable() && r.values[2].rematerializeable()
	case 186:
		return r.values[1] != r.values[2]
	case 187:
		return auxToSym(r.aux[0]) == nil
	case 188:
		return r.values[0].Aux == nil
	case 189:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+2*int64(auxIntToInt32(r.nums[2]))) && auxToSym(r.aux[2]) == nil
	case 190:
		return is32Bit(int64(auxIntToInt32(r.nums[0])) + int64(auxIntToInt64(r.nums[2]))*2)
	case 191:
		return is32Bit(int64(auxIntToInt32(r.nums[0])) + int64(auxIntToInt32(r.nums[2]))*2)
	case 192:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+4*int64(auxIntToInt32(r.nums[2]))) && auxToSym(r.aux[2]) == nil
	case 193:
		return is32Bit(int64(auxIntToInt32(r.nums[0])) + int64(auxIntToInt64(r.nums[2]))*4)
	case 194:
		return is32Bit(int64(auxIntToInt32(r.nums[0])) + int64(auxIntToInt32(r.nums[2]))*4)
	case 195:
		return is32Bit(int64(auxIntToInt32(r.nums[0])) + int64(auxIntToInt64(r.nums[2]))*8)
	case 196:
		return is32Bit(int64(auxIntToInt32(r.nums[0])) + int64(auxIntToInt32(r.nums[2]))*8)
	case 197:
		return r.values[2].Uses == 1
	case 198:
		return auxIntToInt8(r.nums[2]) == (8)
	case 199:
		return canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])) && ValAndOff(auxIntToValAndOff(r.nums[0])).canAdd32(auxIntToInt32(r.nums[1]))
	case 200:
		return uint32(auxIntToInt32(r.nums[1]))&0x80000000 == 0
	case 201:
		return r.types[0].Size() == r.types[1].Size()
	case 202:
		return symIsRO(auxToSym(r.aux[0])) && is32BitInt(r.types[0])
	case 203:
		return symIsRO(auxToSym(r.aux[0])) && is64BitInt(r.types[0])
	case 204:
		return isSamePtr(r.values[1], r.values[4]) && r.values[2].Uses == 1 && r.values[3].Uses == 1 && clobber(r.values[3], r.values[2])
	case 205:
		return r.values[2].Uses == 1 && buildcfg.GOAMD64 >= 3
	case 206:
		return symIsRO(auxToSym(r.aux[2]))
	case 207:
		return r.values[2].Uses == 1 && sequentialAddresses(r.values[3], r.values[1], int64(auxIntToValAndOff(r.nums[2]).Off()+8-auxIntToValAndOff(r.nums[0]).Off())) && auxIntToValAndOff(r.nums[2]).Val() == 0 && auxIntToValAndOff(r.nums[0]).Val() == 0 && setPos(r.values[0], r.values[2].Pos) && clobber(r.values[2])
	case 208:
		return r.values[2].Uses == 1 && sequentialAddresses(r.values[1], r.values[3], int64(auxIntToValAndOff(r.nums[0]).Off()+8-auxIntToValAndOff(r.nums[2]).Off())) && auxIntToValAndOff(r.nums[0]).Val() == 0 && auxIntToValAndOff(r.nums[2]).Val() == 0 && setPos(r.values[0], r.values[2].Pos) && clobber(r.values[2])
	case 209:
		return auxIntToFloat64(r.nums[2]) == auxIntToFloat64(r.nums[2])
	case 210:
		return auxIntToFloat32(r.nums[2]) == auxIntToFloat32(r.nums[2])
	case 211:
		return r.values[0].Type.Size() <= 4 && canMulStrengthReduce32(r.f.Config, auxIntToInt32(r.nums[0]))
	case 212:
		return is32Bit(int64(auxIntToInt32(r.nums[0])) * int64(auxIntToInt32(r.nums[1])))
	case 213:
		return canMulStrengthReduce(r.f.Config, int64(auxIntToInt32(r.nums[0])))
	case 214:
		return auxIntToInt32(r.nums[0]) != -(1 << 31)
	case 215:
		return auxIntToInt32(r.nums[1]) != -(1 << 31)
	case 216:
		return isUnsignedPowerOfTwo(uint64(auxIntToInt64(r.nums[1]))) && uint64(auxIntToInt64(r.nums[1])) >= 1<<31
	case 217:
		return auxIntToInt32(r.nums[2])&31 == 0
	case 218:
		return auxIntToInt32(r.nums[3])&31 == 0
	case 219:
		return auxIntToInt32(r.nums[2])&31 == 31
	case 220:
		return auxIntToInt32(r.nums[3])&31 == 31
	case 221:
		return buildcfg.GOAMD64 >= 3 && canMergeLoad(r.values[0], r.values[1]) && clobber(r.values[1])
	case 222:
		return auxIntToInt32(r.nums[2])&63 == 0
	case 223:
		return auxIntToInt32(r.nums[3])&63 == 0
	case 224:
		return auxIntToInt32(r.nums[2])&63 == 63
	case 225:
		return auxIntToInt32(r.nums[3])&63 == 63
	case 226:
		return auxIntToInt8(r.nums[1]) == (0)
	case 227:
		return auxIntToInt32(r.nums[1]) == (128)
	case 228:
		return isUnsignedPowerOfTwo(uint32(auxIntToInt32(r.nums[1])))
	case 229:
		return isUnsignedPowerOfTwo(uint64(auxIntToInt32(r.nums[1])))
	case 230:
		return isUnsignedPowerOfTwo(uint64(auxIntToInt64(r.nums[2])))
	case 231:
		return auxIntToInt32(r.nums[1]) == (1)
	case 232:
		return auxIntToInt8(r.nums[2]) == (63)
	case 233:
		return auxIntToInt8(r.nums[4]) == (63)
	case 234:
		return r.values[2] == r.values[3]
	case 235:
		return auxIntToInt8(r.nums[2]) == (31)
	case 236:
		return auxIntToInt8(r.nums[4]) == (31)
	case 237:
		return r.values[2] == r.values[5] && r.values[2].Uses == 2
	case 238:
		return auxIntToInt32(r.nums[5]) == (1)
	case 239:
		return auxIntToInt64(r.nums[5]) == (1)
	case 240:
		return isUnsignedPowerOfTwo(uint32(auxIntToInt32(r.nums[2])))
	case 241:
		return isUnsignedPowerOfTwo(uint64(auxIntToInt32(r.nums[2])))
	case 242:
		return isUnsignedPowerOfTwo(uint64(auxIntToInt64(r.nums[3])))
	case 243:
		return auxIntToInt8(r.nums[3]) == (63)
	case 244:
		return auxIntToInt8(r.nums[5]) == (63)
	case 245:
		return r.values[3] == r.values[4]
	case 246:
		return auxIntToInt8(r.nums[3]) == (31)
	case 247:
		return auxIntToInt8(r.nums[5]) == (31)
	case 248:
		return auxIntToInt16(r.nums[1]) == (1)
	case 249:
		return auxIntToInt8(r.nums[0]) == (1)
	case 250:
		return auxIntToInt8(r.nums[0]) < 31
	case 251:
		return auxIntToInt8(r.nums[0]) < 63
	case 252:
		return auxIntToInt64(r.nums[2])&31 < 8
	case 253:
		return auxIntToInt64(r.nums[1])&31 >= 8
	case 254:
		return auxIntToInt64(r.nums[2])&31 < 16
	case 255:
		return auxIntToInt64(r.nums[1])&31 >= 16
	case 256:
		return is32Bit(int64(-auxIntToInt32(r.nums[0])) - int64(auxIntToInt32(r.nums[1])))
	case 257:
		return r.values[1] == r.values[2] && r.values[1].Uses == 2 && clobber(r.values[1])
	case 258:
		return auxIntToInt8(r.nums[0]) == (-1)
	case 259:
		return r.values[1].Op != OpAMD64MOVLconst
	case 260:
		return r.values[1].Uses == 2 && r.values[1].Block == r.values[0].Block && clobber(r.values[1])
	case 261:
		return auxIntToInt32(r.nums[1]) == (auxIntToInt32(r.nums[0]))
	case 262:
		return auxIntToInt32(r.nums[0]) < 0
	case 263:
		return auxIntToInt32(r.nums[0]) > 0
	case 264:
		return int64(auxIntToInt32(r.nums[0])) == auxIntToInt64(r.nums[1]) && auxIntToInt32(r.nums[0]) == 0
	case 265:
		return int64(auxIntToInt32(r.nums[0])) == auxIntToInt64(r.nums[1]) && auxIntToInt32(r.nums[0]) < 0
	case 266:
		return int64(auxIntToInt32(r.nums[0])) == auxIntToInt64(r.nums[1]) && auxIntToInt32(r.nums[0]) > 0
	case 267:
		return r.values[1].Op != OpAMD64MOVQconst
	case 268:
		return auxIntToInt16(r.nums[0]) == (-1)
	case 269:
		return canMergeLoad(r.values[0], r.values[3]) && clobber(r.values[3])
	case 270:
		return r.values[0].Block.CPUfeatures.hasFeature(CPUavx512)
	case 271:
		return auxIntToUint8(r.nums[1]) == (0)
	case 272:
		return auxIntToUint8(r.nums[0]) == (0)
	case 273:
		return r.values[2].Type.IsFloat()
	case 274:
		return !r.values[2].Type.IsFloat()
	case 275:
		return auxIntToUint8(r.nums[1]) == (3)
	case 276:
		return auxIntToUint8(r.nums[2]) == (3)
	case 277:
		return auxIntToUint8(r.nums[3]) == (3)
	case 278:
		return auxIntToUint8(r.nums[6]) == (3)
	case 279:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[2]))) && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[2])) && r.values[3].Op != OpSB
	case 280:
		return buildcfg.GOAMD64 < 3
	case 281:
		return (is64BitInt(r.types[0]) || isPtr(r.types[0]))
	case 282:
		return is32BitInt(r.types[0])
	case 283:
		return !r.values[3].Type.IsFlags() && r.values[3].Type.Size() == 8 && (is64BitInt(r.types[0]) || isPtr(r.types[0]))
	case 284:
		return !r.values[3].Type.IsFlags() && r.values[3].Type.Size() == 8 && is32BitInt(r.types[0])
	case 285:
		return !r.values[3].Type.IsFlags() && r.values[3].Type.Size() == 8 && is16BitInt(r.types[0])
	case 286:
		return !r.values[3].Type.IsFlags() && r.values[3].Type.Size() == 4 && (is64BitInt(r.types[0]) || isPtr(r.types[0]))
	case 287:
		return !r.values[3].Type.IsFlags() && r.values[3].Type.Size() == 4 && is32BitInt(r.types[0])
	case 288:
		return !r.values[3].Type.IsFlags() && r.values[3].Type.Size() == 4 && is16BitInt(r.types[0])
	case 289:
		return !r.values[3].Type.IsFlags() && r.values[3].Type.Size() == 2 && (is64BitInt(r.types[0]) || isPtr(r.types[0]))
	case 290:
		return !r.values[3].Type.IsFlags() && r.values[3].Type.Size() == 2 && is32BitInt(r.types[0])
	case 291:
		return !r.values[3].Type.IsFlags() && r.values[3].Type.Size() == 2 && is16BitInt(r.types[0])
	case 292:
		return !r.values[3].Type.IsFlags() && r.values[3].Type.Size() == 1 && (is64BitInt(r.types[0]) || isPtr(r.types[0]))
	case 293:
		return !r.values[3].Type.IsFlags() && r.values[3].Type.Size() == 1 && is32BitInt(r.types[0])
	case 294:
		return !r.values[3].Type.IsFlags() && r.values[3].Type.Size() == 1 && is16BitInt(r.types[0])
	case 295:
		return base.ConvertHash.MatchPos(r.values[0].Pos, nil)
	case 296:
		return !base.ConvertHash.MatchPos(r.values[0].Pos, nil)
	case 297:
		return r.values[0].Block.Func.OwnAux.Fn.ABI() != obj.ABIInternal
	case 298:
		return r.types[0].Size() == 16
	case 299:
		return r.types[0].Size() == 32
	case 300:
		return r.types[0].Size() == 64
	case 301:
		return auxIntToInt64(r.nums[0]) == (9)
	case 302:
		return auxIntToInt64(r.nums[0]) == (10)
	case 303:
		return auxIntToInt64(r.nums[0]) == (11)
	case 304:
		return auxIntToInt64(r.nums[0]) >= 13 && auxIntToInt64(r.nums[0]) <= 15
	case 305:
		return auxIntToInt64(r.nums[0]) > 16 && auxIntToInt64(r.nums[0]) < 192 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 306:
		return auxIntToInt64(r.nums[0]) >= 192 && auxIntToInt64(r.nums[0]) <= repMoveThreshold && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 307:
		return auxIntToInt64(r.nums[0]) > repMoveThreshold && auxIntToInt64(r.nums[0])%8 != 0
	case 308:
		return auxIntToInt64(r.nums[0]) > repMoveThreshold && auxIntToInt64(r.nums[0])%8 == 0 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 309:
		return is32Bit(auxIntToInt64(r.nums[0]))
	case 310:
		return auxIntToInt64(r.nums[2]) == (0)
	case 311:
		return auxIntToValAndOff(r.nums[2]).Val64() >= 0 && isSameCall(auxToCall(r.aux[1]), "runtime.memmove") && r.values[2].Uses == 1 && r.values[3].Uses == 1 && r.values[5].Uses == 1 && isInlinableMemmove(r.values[6], r.values[4], auxIntToValAndOff(r.nums[2]).Val64(), r.f.Config) && clobber(r.values[2], r.values[3], r.values[5], r.values[1])
	case 312:
		return auxIntToInt64(r.nums[4]) >= 0 && isSameCall(auxToCall(r.aux[1]), "runtime.memmove") && r.values[1].Uses == 1 && isInlinableMemmove(r.values[2], r.values[3], auxIntToInt64(r.nums[4]), r.f.Config) && clobber(r.values[1])
	case 313:
		return auxToType(r.aux[0]).Size() == 8 && !auxToType(r.aux[0]).IsFloat()
	case 314:
		return auxToType(r.aux[0]).Size() == 16
	case 315:
		return auxToType(r.aux[0]).Size() == 32
	case 316:
		return auxToType(r.aux[0]).Size() == 64
	case 317:
		return auxIntToInt64(r.nums[0]) > 12 && auxIntToInt64(r.nums[0]) < 16
	case 318:
		return auxIntToInt64(r.nums[0]) >= 16 && auxIntToInt64(r.nums[0]) < 192
	case 319:
		return auxIntToInt64(r.nums[0]) >= 192 && auxIntToInt64(r.nums[0]) <= repZeroThreshold
	case 320:
		return auxIntToInt64(r.nums[0]) > repZeroThreshold && auxIntToInt64(r.nums[0])%8 != 0
	case 321:
		return auxIntToInt64(r.nums[0]) > repZeroThreshold && auxIntToInt64(r.nums[0])%8 == 0
	case 322:
		return r.values[1].Uses == 1 && flagify(r.values[2])
	case 323:
		return auxIntToValAndOff(r.nums[0]).Val() == 0
	case 324:
		return auxIntToValAndOff(r.nums[0]).Val() != 0
	case 325:
		return zeroUpper56Bits(r.values[1], 3)
	case 326:
		return zeroUpper32Bits(r.values[1], 3)
	case 327:
		return zeroUpper48Bits(r.values[1], 3)
	case 328:
		return 0 <= auxIntToInt32(r.nums[3]) && auxIntToInt32(r.nums[3]) < 32
	case 329:
		return auxIntToInt32(r.nums[2]) == (0)
	case 330:
		return r.values[1].Uses == 1 && buildcfg.GOARM.Version >= 6
	case 331:
		return !isARMImmRot(uint32(auxIntToInt32(r.nums[0]))) && isARMImmRot(uint32(-auxIntToInt32(r.nums[0])))
	case 332:
		return buildcfg.GOARM.Version == 7 && !isARMImmRot(uint32(auxIntToInt32(r.nums[0]))) && uint32(auxIntToInt32(r.nums[0])) > 0xffff && uint32(-auxIntToInt32(r.nums[0])) <= 0xffff
	case 333:
		return r.types[0] == ((&r.f.Config.Types).UInt16)
	case 334:
		return auxIntToInt32(r.nums[0]) == (8)
	case 335:
		return r.types[1] == ((&r.f.Config.Types).UInt16)
	case 336:
		return auxIntToInt32(r.nums[1]) == (int32(armBFAuxInt(8, 8)))
	case 337:
		return auxIntToInt32(r.nums[1]) == (24)
	case 338:
		return auxIntToInt32(r.nums[2]) == (16)
	case 339:
		return buildcfg.GOARM.Version >= 6
	case 340:
		return int32(auxIntToInt32(r.nums[0])) == -1
	case 341:
		return !isARMImmRot(uint32(auxIntToInt32(r.nums[0]))) && isARMImmRot(^uint32(auxIntToInt32(r.nums[0])))
	case 342:
		return buildcfg.GOARM.Version == 7 && !isARMImmRot(uint32(auxIntToInt32(r.nums[0]))) && uint32(auxIntToInt32(r.nums[0])) > 0xffff && ^uint32(auxIntToInt32(r.nums[0])) <= 0xffff
	case 343:
		return auxIntToFlagConstant(r.nums[1]).uge()
	case 344:
		return auxIntToFlagConstant(r.nums[2]).ult()
	case 345:
		return auxIntToFlagConstant(r.nums[1]).ule()
	case 346:
		return auxIntToFlagConstant(r.nums[2]).ugt()
	case 347:
		return auxIntToFloat64(r.nums[2]) == (0)
	case 348:
		return 0xff < auxIntToInt32(r.nums[0])
	case 349:
		return 0xffff < auxIntToInt32(r.nums[0])
	case 350:
		return 0 <= auxIntToInt32(r.nums[0]) && 0 < auxIntToInt32(r.nums[1]) && auxIntToInt32(r.nums[1]) <= 32 && (1<<uint32(32-auxIntToInt32(r.nums[1]))) <= uint32(auxIntToInt32(r.nums[0]))
	case 351:
		return canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1]))
	case 352:
		return isSamePtr(r.values[1], r.values[4])
	case 353:
		return auxIntToInt32(r.nums[0]) == auxIntToInt32(r.nums[3]) && isSamePtr(r.values[1], r.values[4])
	case 354:
		return int32(auxIntToInt32(r.nums[2])) == -1
	case 355:
		return isPowerOfTwo(auxIntToInt32(r.nums[2]))
	case 356:
		return isPowerOfTwo(auxIntToInt32(r.nums[2])-1) && auxIntToInt32(r.nums[2]) >= 3
	case 357:
		return isPowerOfTwo(auxIntToInt32(r.nums[2])+1) && auxIntToInt32(r.nums[2]) >= 7
	case 358:
		return auxIntToInt32(r.nums[2])%3 == 0 && isPowerOfTwo(auxIntToInt32(r.nums[2])/3)
	case 359:
		return auxIntToInt32(r.nums[2])%5 == 0 && isPowerOfTwo(auxIntToInt32(r.nums[2])/5)
	case 360:
		return auxIntToInt32(r.nums[2])%7 == 0 && isPowerOfTwo(auxIntToInt32(r.nums[2])/7)
	case 361:
		return auxIntToInt32(r.nums[2])%9 == 0 && isPowerOfTwo(auxIntToInt32(r.nums[2])/9)
	case 362:
		return auxIntToInt32(r.nums[2]) == -1
	case 363:
		return auxIntToInt32(r.nums[1]) == (0)
	case 364:
		return auxIntToInt32(r.nums[1]) == -1
	case 365:
		return isPowerOfTwo(auxIntToInt32(r.nums[1]))
	case 366:
		return isPowerOfTwo(auxIntToInt32(r.nums[1])-1) && auxIntToInt32(r.nums[1]) >= 3
	case 367:
		return isPowerOfTwo(auxIntToInt32(r.nums[1])+1) && auxIntToInt32(r.nums[1]) >= 7
	case 368:
		return auxIntToInt32(r.nums[1])%3 == 0 && isPowerOfTwo(auxIntToInt32(r.nums[1])/3)
	case 369:
		return auxIntToInt32(r.nums[1])%5 == 0 && isPowerOfTwo(auxIntToInt32(r.nums[1])/5)
	case 370:
		return auxIntToInt32(r.nums[1])%7 == 0 && isPowerOfTwo(auxIntToInt32(r.nums[1])/7)
	case 371:
		return auxIntToInt32(r.nums[1])%9 == 0 && isPowerOfTwo(auxIntToInt32(r.nums[1])/9)
	case 372:
		return 0 <= auxIntToInt32(r.nums[2]) && auxIntToInt32(r.nums[2]) < 32
	case 373:
		return buildcfg.GOARM.Version == 7
	case 374:
		return auxIntToFlagConstant(r.nums[2]).uge()
	case 375:
		return auxIntToFlagConstant(r.nums[3]).ult()
	case 376:
		return buildcfg.GOARM.Version == 7 && uint64(auxIntToInt32(r.nums[0])) >= uint64(auxIntToInt32(r.nums[1])) && uint64(auxIntToInt32(r.nums[0])) <= 31
	case 377:
		return buildcfg.GOARM.Version == 5
	case 378:
		return buildcfg.GOARM.Version <= 6
	case 379:
		return r.types[0].IsBoolean()
	case 380:
		return (is8BitInt(r.types[0]) && r.types[0].IsSigned())
	case 381:
		return (is8BitInt(r.types[0]) && !r.types[0].IsSigned())
	case 382:
		return (is16BitInt(r.types[0]) && r.types[0].IsSigned())
	case 383:
		return (is16BitInt(r.types[0]) && !r.types[0].IsSigned())
	case 384:
		return auxToType(r.aux[0]).Alignment()%2 == 0
	case 385:
		return auxToType(r.aux[0]).Alignment()%4 == 0
	case 386:
		return auxIntToInt64(r.nums[0])%4 == 0 && auxIntToInt64(r.nums[0]) > 4 && auxIntToInt64(r.nums[0]) <= 512 && auxToType(r.aux[0]).Alignment()%4 == 0 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 387:
		return (auxIntToInt64(r.nums[0]) > 512 || auxToType(r.aux[0]).Alignment()%4 != 0) && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 388:
		return isPowerOfTwo(auxIntToInt32(r.nums[3]))
	case 389:
		return auxIntToInt32(r.nums[3]) != 0
	case 390:
		return auxIntToInt64(r.nums[0])%4 == 0 && auxIntToInt64(r.nums[0]) > 4 && auxIntToInt64(r.nums[0]) <= 512 && auxToType(r.aux[0]).Alignment()%4 == 0
	case 391:
		return auxIntToInt64(r.nums[0]) > 512 || auxToType(r.aux[0]).Alignment()%4 != 0
	case 392:
		return auxIntToFlagConstant(r.nums[1]).eq()
	case 393:
		return !auxIntToFlagConstant(r.nums[1]).eq()
	case 394:
		return auxIntToInt32(r.nums[3]) == (0)
	case 395:
		return auxIntToFlagConstant(r.nums[1]).ge()
	case 396:
		return !auxIntToFlagConstant(r.nums[1]).ge()
	case 397:
		return auxIntToFlagConstant(r.nums[1]).geNoov()
	case 398:
		return !auxIntToFlagConstant(r.nums[1]).geNoov()
	case 399:
		return auxIntToFlagConstant(r.nums[1]).gt()
	case 400:
		return !auxIntToFlagConstant(r.nums[1]).gt()
	case 401:
		return auxIntToFlagConstant(r.nums[1]).gtNoov()
	case 402:
		return !auxIntToFlagConstant(r.nums[1]).gtNoov()
	case 403:
		return auxIntToFlagConstant(r.nums[1]).le()
	case 404:
		return !auxIntToFlagConstant(r.nums[1]).le()
	case 405:
		return auxIntToFlagConstant(r.nums[1]).leNoov()
	case 406:
		return !auxIntToFlagConstant(r.nums[1]).leNoov()
	case 407:
		return auxIntToFlagConstant(r.nums[1]).lt()
	case 408:
		return !auxIntToFlagConstant(r.nums[1]).lt()
	case 409:
		return auxIntToFlagConstant(r.nums[1]).ltNoov()
	case 410:
		return !auxIntToFlagConstant(r.nums[1]).ltNoov()
	case 411:
		return auxIntToFlagConstant(r.nums[1]).ne()
	case 412:
		return !auxIntToFlagConstant(r.nums[1]).ne()
	case 413:
		return !auxIntToFlagConstant(r.nums[1]).uge()
	case 414:
		return auxIntToFlagConstant(r.nums[1]).ugt()
	case 415:
		return !auxIntToFlagConstant(r.nums[1]).ugt()
	case 416:
		return !auxIntToFlagConstant(r.nums[1]).ule()
	case 417:
		return auxIntToFlagConstant(r.nums[1]).ult()
	case 418:
		return !auxIntToFlagConstant(r.nums[1]).ult()
	case 419:
		return r.types[3] == (types.TypeFlags)
	case 420:
		return auxIntToInt64(r.nums[4]) == (-1)
	case 421:
		return r.types[5] == ((&r.f.Config.Types).UInt64)
	case 422:
		return auxIntToInt64(r.nums[5]) == (0)
	case 423:
		return r.values[0].Type.Size() <= 4 && r.values[2].Uses == 1 && clobber(r.values[2])
	case 424:
		return r.values[2].Uses == 1 && r.values[3].Uses == 1 && !r.types[0].IsPtrShaped()
	case 425:
		return clobberIfDead(r.values[2])
	case 426:
		return auxIntToInt64(r.nums[2]) == (63)
	case 427:
		return r.values[2].Uses == 1 && r.values[3].Uses == 1
	case 428:
		return auxIntToInt64(r.nums[3]) == (63)
	case 429:
		return is32Bit(auxIntToInt64(r.nums[0]) + int64(auxIntToInt32(r.nums[1])))
	case 430:
		return auxIntToInt64(r.nums[0]) < 0
	case 431:
		return auxIntToArm64BitField(r.nums[1]) == (armBFAuxInt(8, 8))
	case 432:
		return auxIntToArm64BitField(r.nums[1]) == (armBFAuxInt(8, 24))
	case 433:
		return uint32(auxIntToInt64(r.nums[2])) == 0xff00ff00 && uint32(auxIntToInt64(r.nums[4])) == 0x00ff00ff
	case 434:
		return auxIntToInt64(r.nums[1]) == (8)
	case 435:
		return (uint64(auxIntToInt64(r.nums[2])) == 0xff00ff00ff00ff00 && uint64(auxIntToInt64(r.nums[4])) == 0x00ff00ff00ff00ff)
	case 436:
		return (uint64(auxIntToInt64(r.nums[2])) == 0xff00ff00 && uint64(auxIntToInt64(r.nums[4])) == 0x00ff00ff)
	case 437:
		return auxIntToInt64(r.nums[1]) == (64 - auxIntToInt64(r.nums[0]))
	case 438:
		return auxIntToInt64(r.nums[0]) < 32 && r.types[0].Size() == 4 && auxIntToArm64BitField(r.nums[1]) == armBFAuxInt(32-auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[0]))
	case 439:
		return auxIntToInt64(r.nums[0]) == (-1)
	case 440:
		return isARM64BFMask(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1]))
	case 441:
		return isARM64BFMask(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[0]), 0)
	case 442:
		return isARM64BFMask(0, auxIntToInt64(r.nums[0]), 0)
	case 443:
		return auxIntToInt64(r.nums[1]) == (auxIntToInt64(r.nums[0]))
	case 444:
		return auxIntToInt32(r.nums[0]) < 0 && auxIntToInt32(r.nums[0]) != -1<<31
	case 445:
		return auxIntToInt64(r.nums[0]) < 0 && auxIntToInt64(r.nums[0]) != -1<<63
	case 446:
		return clobberIfDead(r.values[1])
	case 447:
		return 0xff < auxIntToInt64(r.nums[0])
	case 448:
		return 0xffff < auxIntToInt64(r.nums[0])
	case 449:
		return 0xffffffff < auxIntToInt64(r.nums[0])
	case 450:
		return 0 <= auxIntToInt64(r.nums[1]) && auxIntToInt64(r.nums[1]) < auxIntToInt64(r.nums[0])
	case 451:
		return 0 <= auxIntToInt64(r.nums[0]) && 0 < auxIntToInt64(r.nums[1]) && auxIntToInt64(r.nums[1]) <= 63 && (1<<uint64(64-auxIntToInt64(r.nums[1]))) <= uint64(auxIntToInt64(r.nums[0]))
	case 452:
		return auxIntToInt64(r.nums[1]) == (-1)
	case 453:
		return auxIntToInt64(r.nums[1]) == (0)
	case 454:
		return auxIntToInt64(r.nums[2]) == (-1)
	case 455:
		return auxIntToInt64(r.nums[2]) == (1)
	case 456:
		return auxIntToInt64(r.nums[1]) == (1)
	case 457:
		return ccARM64Eval(auxIntToOp(r.nums[0]), r.values[2]) > 0
	case 458:
		return ccARM64Eval(auxIntToOp(r.nums[0]), r.values[2]) < 0
	case 459:
		return auxIntToOp(r.nums[0]) == OpARM64NotEqual && flagArg(r.values[4]) != nil
	case 460:
		return auxIntToOp(r.nums[0]) == OpARM64Equal && flagArg(r.values[4]) != nil
	case 461:
		return ccARM64Eval(auxIntToOp(r.nums[0]), r.values[1]) < 0
	case 462:
		return auxIntToOp(r.nums[0]) == OpARM64NotEqual && flagArg(r.values[3]) != nil
	case 463:
		return auxIntToOp(r.nums[0]) == OpARM64Equal && flagArg(r.values[3]) != nil
	case 464:
		return ccARM64Eval(auxIntToOp(r.nums[0]), r.values[1]) > 0
	case 465:
		return auxIntToInt64(r.nums[2]) != 0
	case 466:
		return r.values[1].Block.Func.useFMA(r.values[0])
	case 467:
		return auxIntToFloat64(r.nums[1]) == (0)
	case 468:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+auxIntToInt64(r.nums[1])) && (r.values[2].Op != OpSB || !r.f.Config.ctxt.Flag_dynlink)
	case 469:
		return auxIntToInt32(r.nums[0]) == 0 && auxToSym(r.aux[0]) == nil
	case 470:
		return auxIntToInt64(r.nums[1]) == (3)
	case 471:
		return canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])) && is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[1]))) && (r.values[2].Op != OpSB || !r.f.Config.ctxt.Flag_dynlink)
	case 472:
		return auxIntToInt64(r.nums[2]) == (3)
	case 473:
		return is32Bit(auxIntToInt64(r.nums[2]) << 3)
	case 474:
		return auxIntToInt64(r.nums[1]) == (2)
	case 475:
		return auxIntToInt64(r.nums[2]) == (2)
	case 476:
		return is32Bit(auxIntToInt64(r.nums[2]) << 2)
	case 477:
		return r.values[4].Block.Func.useFMA(r.values[0])
	case 478:
		return auxIntToInt64(r.nums[3]) == (-1)
	case 479:
		return isPowerOfTwo(auxIntToInt64(r.nums[3]))
	case 480:
		return isPowerOfTwo(auxIntToInt64(r.nums[3])-1) && auxIntToInt64(r.nums[3]) >= 3
	case 481:
		return isPowerOfTwo(auxIntToInt64(r.nums[3])+1) && auxIntToInt64(r.nums[3]) >= 7
	case 482:
		return auxIntToInt64(r.nums[3])%3 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[3])/3)
	case 483:
		return auxIntToInt64(r.nums[3])%5 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[3])/5)
	case 484:
		return auxIntToInt64(r.nums[3])%7 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[3])/7)
	case 485:
		return auxIntToInt64(r.nums[3])%9 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[3])/9)
	case 486:
		return isPowerOfTwo(auxIntToInt64(r.nums[2]))
	case 487:
		return isPowerOfTwo(auxIntToInt64(r.nums[2])-1) && auxIntToInt64(r.nums[2]) >= 3
	case 488:
		return isPowerOfTwo(auxIntToInt64(r.nums[2])+1) && auxIntToInt64(r.nums[2]) >= 7
	case 489:
		return auxIntToInt64(r.nums[2])%3 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[2])/3)
	case 490:
		return auxIntToInt64(r.nums[2])%5 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[2])/5)
	case 491:
		return auxIntToInt64(r.nums[2])%7 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[2])/7)
	case 492:
		return auxIntToInt64(r.nums[2])%9 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[2])/9)
	case 493:
		return int32(auxIntToInt64(r.nums[3])) == -1
	case 494:
		return int32(auxIntToInt64(r.nums[2])) == 0
	case 495:
		return int32(auxIntToInt64(r.nums[3])) == 1
	case 496:
		return isPowerOfTwo(auxIntToInt64(r.nums[3])-1) && int32(auxIntToInt64(r.nums[3])) >= 3
	case 497:
		return isPowerOfTwo(auxIntToInt64(r.nums[3])+1) && int32(auxIntToInt64(r.nums[3])) >= 7
	case 498:
		return auxIntToInt64(r.nums[3])%3 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[3])/3) && is32Bit(auxIntToInt64(r.nums[3]))
	case 499:
		return auxIntToInt64(r.nums[3])%5 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[3])/5) && is32Bit(auxIntToInt64(r.nums[3]))
	case 500:
		return auxIntToInt64(r.nums[3])%7 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[3])/7) && is32Bit(auxIntToInt64(r.nums[3]))
	case 501:
		return auxIntToInt64(r.nums[3])%9 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[3])/9) && is32Bit(auxIntToInt64(r.nums[3]))
	case 502:
		return int32(auxIntToInt64(r.nums[2])) == -1
	case 503:
		return int32(auxIntToInt64(r.nums[2])) == 1
	case 504:
		return isPowerOfTwo(auxIntToInt64(r.nums[2])-1) && int32(auxIntToInt64(r.nums[2])) >= 3
	case 505:
		return isPowerOfTwo(auxIntToInt64(r.nums[2])+1) && int32(auxIntToInt64(r.nums[2])) >= 7
	case 506:
		return auxIntToInt64(r.nums[2])%3 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[2])/3) && is32Bit(auxIntToInt64(r.nums[2]))
	case 507:
		return auxIntToInt64(r.nums[2])%5 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[2])/5) && is32Bit(auxIntToInt64(r.nums[2]))
	case 508:
		return auxIntToInt64(r.nums[2])%7 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[2])/7) && is32Bit(auxIntToInt64(r.nums[2]))
	case 509:
		return auxIntToInt64(r.nums[2])%9 == 0 && isPowerOfTwo(auxIntToInt64(r.nums[2])/9) && is32Bit(auxIntToInt64(r.nums[2]))
	case 510:
		return r.values[0].Type.Size() <= 1
	case 511:
		return auxIntToInt64(r.nums[1]) >= 8
	case 512:
		return auxIntToInt64(r.nums[1]) < 8
	case 513:
		return auxIntToArm64BitField(r.nums[1]).width() <= 8
	case 514:
		return uint64(auxIntToInt64(r.nums[1]))&uint64(0xffffffffffffff80) == 0
	case 515:
		return is32Bit(auxIntToInt64(r.nums[2]) << 1)
	case 516:
		return r.values[0].Type.Size() <= 2
	case 517:
		return auxIntToInt64(r.nums[1]) >= 16
	case 518:
		return auxIntToInt64(r.nums[1]) < 16
	case 519:
		return auxIntToArm64BitField(r.nums[1]).width() <= 16
	case 520:
		return uint64(auxIntToInt64(r.nums[1]))&uint64(0xffffffffffff8000) == 0
	case 521:
		return r.values[0].Type.Size() <= 4
	case 522:
		return auxIntToInt64(r.nums[1]) >= 32
	case 523:
		return auxIntToInt64(r.nums[1]) < 32
	case 524:
		return auxIntToArm64BitField(r.nums[1]).width() <= 32
	case 525:
		return uint64(auxIntToInt64(r.nums[1]))&uint64(0xffffffff80000000) == 0
	case 526:
		return canMulStrengthReduce(r.f.Config, auxIntToInt64(r.nums[2]))
	case 527:
		return r.values[1].Uses == 1 && r.values[2].Uses == 1
	case 528:
		return r.values[0].Type.Size() <= 4 && canMulStrengthReduce32(r.f.Config, int32(auxIntToInt64(r.nums[2])))
	case 529:
		return auxIntToInt64(r.nums[2]) == ^((1<<uint(auxIntToArm64BitField(r.nums[1]).width()) - 1) << uint(auxIntToArm64BitField(r.nums[1]).lsb()))
	case 530:
		return auxIntToInt64(r.nums[2]) == ^(1<<uint(auxIntToArm64BitField(r.nums[1]).width()) - 1)
	case 531:
		return auxIntToInt64(r.nums[1])|auxIntToInt64(r.nums[0]) == ^0
	case 532:
		return auxIntToInt64(r.nums[1]) == ^(auxIntToInt64(r.nums[3])<<auxIntToInt64(r.nums[0])) && auxIntToInt64(r.nums[3])&(auxIntToInt64(r.nums[3])+1) == 0 && auxIntToInt64(r.nums[3]) > 0 && auxIntToInt64(r.nums[0])+log64(auxIntToInt64(r.nums[3])+1) <= 64
	case 533:
		return auxIntToInt64(r.nums[3]) == (auxIntToInt64(r.nums[0]))
	case 534:
		return auxIntToInt64(r.nums[0]) == auxIntToArm64BitField(r.nums[1]).width()
	case 535:
		return auxIntToInt64(r.nums[3]) > auxIntToInt64(r.nums[0]) && auxIntToInt64(r.nums[1]) == ^((1<<uint(64-auxIntToInt64(r.nums[3]))-1)<<uint64(auxIntToInt64(r.nums[3])-auxIntToInt64(r.nums[0])))
	case 536:
		return auxIntToInt64(r.nums[3]) < auxIntToInt64(r.nums[0]) && auxIntToInt64(r.nums[1]) == ^(1<<uint(64-auxIntToInt64(r.nums[0]))-1)
	case 537:
		return r.types[6] == ((&r.f.Config.Types).UInt64)
	case 538:
		return r.values[1].Uses == 1 && auxIntToInt64(r.nums[1]) <= auxIntToArm64BitField(r.nums[0]).lsb()
	case 539:
		return r.values[1].Uses == 1 && auxIntToInt64(r.nums[1]) > auxIntToArm64BitField(r.nums[0]).lsb()
	case 540:
		return 0 < auxIntToInt64(r.nums[0]) && auxIntToInt64(r.nums[0]) < 64
	case 541:
		return isARM64BFMask(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1]), 0)
	case 542:
		return auxIntToInt64(r.nums[0])+auxIntToArm64BitField(r.nums[1]).width()+auxIntToArm64BitField(r.nums[1]).lsb() < 64
	case 543:
		return auxIntToInt64(r.nums[1]) > auxIntToInt64(r.nums[0])
	case 544:
		return auxIntToInt64(r.nums[1]) <= auxIntToInt64(r.nums[0])
	case 545:
		return auxIntToInt64(r.nums[0]) < 32
	case 546:
		return auxIntToInt64(r.nums[0]) < 16
	case 547:
		return auxIntToInt64(r.nums[0]) < 8
	case 548:
		return auxIntToInt64(r.nums[0]) < auxIntToArm64BitField(r.nums[1]).lsb()
	case 549:
		return auxIntToInt64(r.nums[0]) >= auxIntToArm64BitField(r.nums[1]).lsb() && auxIntToInt64(r.nums[0]) < auxIntToArm64BitField(r.nums[1]).lsb()+auxIntToArm64BitField(r.nums[1]).width()
	case 550:
		return auxIntToInt64(r.nums[0]) >= 32
	case 551:
		return auxIntToInt64(r.nums[0]) >= 16
	case 552:
		return auxIntToInt64(r.nums[0]) >= 8
	case 553:
		return auxIntToInt64(r.nums[1]) < auxIntToInt64(r.nums[0])
	case 554:
		return isARM64BFMask(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[0]))
	case 555:
		return auxIntToInt64(r.nums[0]) < auxIntToArm64BitField(r.nums[1]).width()
	case 556:
		return auxIntToInt64(r.nums[0]) == auxIntToArm64BitField(r.nums[1]).lsb()
	case 557:
		return auxIntToInt64(r.nums[0]) > auxIntToArm64BitField(r.nums[1]).lsb() && auxIntToInt64(r.nums[0]) < auxIntToArm64BitField(r.nums[1]).lsb()+auxIntToArm64BitField(r.nums[1]).width()
	case 558:
		return auxIntToInt64(r.nums[1]) < auxIntToArm64BitField(r.nums[0]).width()
	case 559:
		return isARM64BFMask(0, auxIntToInt64(r.nums[1]), 0) && auxIntToArm64BitField(r.nums[0]).lsb()+auxIntToArm64BitField(r.nums[0]).width() <= arm64BFWidth(auxIntToInt64(r.nums[1]), 0)
	case 560:
		return r.values[1].Uses == 1 && auxIntToArm64BitField(r.nums[0]).lsb() < 32
	case 561:
		return r.values[1].Uses == 1 && auxIntToArm64BitField(r.nums[0]).lsb() < 16
	case 562:
		return r.values[1].Uses == 1 && auxIntToArm64BitField(r.nums[0]).lsb() < 8
	case 563:
		return auxIntToInt64(r.nums[1])+auxIntToArm64BitField(r.nums[0]).width()+auxIntToArm64BitField(r.nums[0]).lsb() < 64
	case 564:
		return auxIntToInt64(r.nums[1]) == auxIntToArm64BitField(r.nums[0]).lsb()
	case 565:
		return auxIntToInt64(r.nums[1]) < auxIntToArm64BitField(r.nums[0]).lsb()
	case 566:
		return auxIntToInt64(r.nums[1]) > auxIntToArm64BitField(r.nums[0]).lsb() && auxIntToInt64(r.nums[1]) < auxIntToArm64BitField(r.nums[0]).lsb()+auxIntToArm64BitField(r.nums[0]).width()
	case 567:
		return uint32(auxIntToInt64(r.nums[2])) == 1
	case 568:
		return isPowerOfTwo(auxIntToInt64(r.nums[2])) && is32Bit(auxIntToInt64(r.nums[2]))
	case 569:
		return r.types[0] == ((&r.f.Config.Types).UInt64)
	case 570:
		return r.types[0] == ((&r.f.Config.Types).UInt32)
	case 571:
		return uint32(auxIntToInt64(r.nums[1])) == 1
	case 572:
		return flagArg(r.values[3]) != nil
	case 573:
		return flagArg(r.values[3]) == nil
	case 574:
		return auxIntToBool(r.nums[0]) == (false)
	case 575:
		return (is32BitInt(r.types[0]) && r.types[0].IsSigned())
	case 576:
		return (is32BitInt(r.types[0]) && !r.types[0].IsSigned())
	case 577:
		return auxIntToInt64(r.nums[0]) == (13)
	case 578:
		return auxIntToInt64(r.nums[0]) == (14)
	case 579:
		return auxIntToInt64(r.nums[0]) == (15)
	case 580:
		return auxIntToInt64(r.nums[0]) > 16 && auxIntToInt64(r.nums[0]) <= 24
	case 581:
		return auxIntToInt64(r.nums[0]) > 24 && auxIntToInt64(r.nums[0]) <= 32
	case 582:
		return auxIntToInt64(r.nums[0]) > 32 && auxIntToInt64(r.nums[0]) <= 40
	case 583:
		return auxIntToInt64(r.nums[0]) > 40 && auxIntToInt64(r.nums[0]) <= 48
	case 584:
		return auxIntToInt64(r.nums[0]) > 48 && auxIntToInt64(r.nums[0]) <= 56
	case 585:
		return auxIntToInt64(r.nums[0]) > 56 && auxIntToInt64(r.nums[0]) <= 64
	case 586:
		return auxIntToInt64(r.nums[0]) > 64 && auxIntToInt64(r.nums[0]) < 192 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 587:
		return auxIntToInt64(r.nums[0]) >= 192 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 588:
		return auxIntToInt64(r.nums[3]) >= 0 && isSameCall(auxToCall(r.aux[1]), "runtime.memmove") && r.values[2].Uses == 1 && r.values[4].Uses == 1 && r.values[6].Uses == 1 && isInlinableMemmove(r.values[7], r.values[5], auxIntToInt64(r.nums[3]), r.f.Config) && clobber(r.values[2], r.values[4], r.values[6], r.values[1])
	case 589:
		return auxIntToInt64(r.nums[0]) > 16 && auxIntToInt64(r.nums[0]) < 192
	case 590:
		return auxIntToInt64(r.nums[0]) >= 192
	case 591:
		return oneBit(auxIntToInt64(r.nums[1]))
	case 592:
		return oneBit(int64(uint32(auxIntToInt32(r.nums[1]))))
	case 593:
		return auxIntToInt64(r.nums[1]) != 0
	case 594:
		return oneBit(int64(uint32(auxIntToInt64(r.nums[1]))))
	case 595:
		return int32(auxIntToInt64(r.nums[1])) == 0
	case 596:
		return int32(auxIntToInt64(r.nums[1])) != 0
	case 597:
		return !isARM64addcon(auxIntToInt64(r.nums[0]))
	case 598:
		return !isARM64bitcon(uint64(auxIntToInt64(r.nums[0])))
	case 599:
		return !isARM64addcon(int64(auxIntToInt32(r.nums[0])))
	case 600:
		return !isARM64bitcon(uint64(auxIntToInt32(r.nums[0])) | uint64(auxIntToInt32(r.nums[0]))<<32)
	case 601:
		return r.values[2].Block.Func.useFMA(r.values[0])
	case 602:
		return r.types[2] == ((&r.f.Config.Types).UInt16)
	case 603:
		return auxIntToInt64(r.nums[2]) == (8)
	case 604:
		return uint32(auxIntToInt64(r.nums[3])) == 0xff00ff00 && uint32(auxIntToInt64(r.nums[5])) == 0x00ff00ff
	case 605:
		return uint64(auxIntToInt64(r.nums[4])) == 0xff00ff00ff00ff00 && uint64(auxIntToInt64(r.nums[7])) == 0x00ff00ff00ff00ff
	case 606:
		return uint64(auxIntToInt64(r.nums[4])) == 0xff00ff00 && uint64(auxIntToInt64(r.nums[6])) == 0x00ff00ff
	case 607:
		return r.values[2].Uses == 1 && auxIntToInt64(r.nums[2]) > 0 && auxIntToInt64(r.nums[2]) <= 4
	case 608:
		return is32Bit(auxIntToInt64(r.nums[0]) + auxIntToInt64(r.nums[1]))
	case 609:
		return is32Bit(auxIntToInt64(r.nums[0]) - auxIntToInt64(r.nums[1]))
	case 610:
		return is32Bit(auxIntToInt64(r.nums[0])) && auxIntToInt64(r.nums[0])&0xffff == 0 && auxIntToInt64(r.nums[0]) != 0
	case 611:
		return is12Bit(auxIntToInt64(r.nums[2]) << auxIntToInt64(r.nums[0]))
	case 612:
		return auxIntToInt64(r.nums[2]) == 0
	case 613:
		return auxIntToInt64(r.nums[1]) >= 0 && int64(uint8(auxIntToInt64(r.nums[1]))) == auxIntToInt64(r.nums[1])
	case 614:
		return auxIntToInt64(r.nums[1]) >= 0 && int64(int8(auxIntToInt64(r.nums[1]))) == auxIntToInt64(r.nums[1])
	case 615:
		return auxIntToInt64(r.nums[1]) >= 0 && int64(uint16(auxIntToInt64(r.nums[1]))) == auxIntToInt64(r.nums[1])
	case 616:
		return auxIntToInt64(r.nums[1]) >= 0 && int64(int16(auxIntToInt64(r.nums[1]))) == auxIntToInt64(r.nums[1])
	case 617:
		return auxIntToInt64(r.nums[1]) >= 0 && int64(uint32(auxIntToInt64(r.nums[1]))) == auxIntToInt64(r.nums[1])
	case 618:
		return auxIntToInt64(r.nums[1]) >= 0 && int64(int32(auxIntToInt64(r.nums[1]))) == auxIntToInt64(r.nums[1])
	case 619:
		return r.values[1].Uses == 1 && is12Bit(-auxIntToInt64(r.nums[1]))
	case 620:
		return is32Bit(auxIntToInt64(r.nums[0]) | auxIntToInt64(r.nums[1]))
	case 621:
		return is32Bit(auxIntToInt64(r.nums[3]) - auxIntToInt64(r.nums[1]))
	case 622:
		return uint64(auxIntToInt64(r.nums[0])) > uint64(auxIntToInt64(r.nums[1]))
	case 623:
		return uint64(auxIntToInt64(r.nums[0])) <= uint64(auxIntToInt64(r.nums[1]))
	case 624:
		return 0xff < uint64(auxIntToInt64(r.nums[0]))
	case 625:
		return 0xffff < uint64(auxIntToInt64(r.nums[0]))
	case 626:
		return uint64(auxIntToInt64(r.nums[1])) < uint64(auxIntToInt64(r.nums[0]))
	case 627:
		return 0 < auxIntToInt64(r.nums[1]) && auxIntToInt64(r.nums[1]) <= 63 && 0xffffffffffffffff>>uint64(auxIntToInt64(r.nums[1])) < uint64(auxIntToInt64(r.nums[0]))
	case 628:
		return auxIntToInt64(r.nums[0]) > auxIntToInt64(r.nums[1])
	case 629:
		return auxIntToInt64(r.nums[0]) <= auxIntToInt64(r.nums[1])
	case 630:
		return 0x7f < auxIntToInt64(r.nums[0])
	case 631:
		return auxIntToInt64(r.nums[0]) <= -0x80
	case 632:
		return 0x7fff < auxIntToInt64(r.nums[0])
	case 633:
		return auxIntToInt64(r.nums[0]) <= -0x8000
	case 634:
		return 0 <= auxIntToInt64(r.nums[0]) && 0 < auxIntToInt64(r.nums[1]) && auxIntToInt64(r.nums[1]) <= 63 && 0xffffffffffffffff>>uint64(auxIntToInt64(r.nums[1])) < uint64(auxIntToInt64(r.nums[0]))
	case 635:
		return uint64(auxIntToInt64(r.nums[2])) >= 0 && uint64(auxIntToInt64(r.nums[2])) <= 31
	case 636:
		return auxIntToInt64(r.nums[2]) == (31)
	case 637:
		return uint64(auxIntToInt64(r.nums[1])) >= 64
	case 638:
		return auxIntToInt64(r.nums[0]) < r.types[0].Size()*8-1
	case 639:
		return auxIntToInt64(r.nums[0]) >= r.types[0].Size()*8-1
	case 640:
		return uint64(auxIntToInt64(r.nums[2])) >= 64
	case 641:
		return auxIntToInt64(r.nums[0]) >= 0 && auxIntToInt64(r.nums[0]) <= 31
	case 642:
		return r.values[5].Block.Func.useFMA(r.values[0])
	case 643:
		return is32Bit(-auxIntToInt64(r.nums[0]) - auxIntToInt64(r.nums[1]))
	case 644:
		return is32Bit(-auxIntToInt64(r.nums[0]) + auxIntToInt64(r.nums[1]))
	case 645:
		return is32Bit(auxIntToInt64(r.nums[0]) ^ auxIntToInt64(r.nums[1]))
	case 646:
		return auxIntToInt64(r.nums[3]) == (0)
	case 647:
		return auxIntToInt64(r.nums[2]) >= -2048 && auxIntToInt64(r.nums[2]) <= 2047
	case 648:
		return auxIntToInt64(r.nums[1]) >= 0
	case 649:
		return auxIntToInt64(r.nums[1]) < 0
	case 650:
		return auxIntToInt64(r.nums[1]) > 0
	case 651:
		return auxIntToInt64(r.nums[1]) <= 0
	case 652:
		return !r.f.Config.BigEndian
	case 653:
		return r.f.Config.BigEndian
	case 654:
		return uint32(auxIntToInt64(r.nums[2])) < 16
	case 655:
		return uint32(auxIntToInt64(r.nums[1])) >= 16
	case 656:
		return uint32(auxIntToInt64(r.nums[2])) < 32
	case 657:
		return uint32(auxIntToInt64(r.nums[1])) >= 32
	case 658:
		return uint32(auxIntToInt64(r.nums[2])) < 8
	case 659:
		return uint32(auxIntToInt64(r.nums[1])) >= 8
	case 660:
		return auxIntToInt32(r.nums[2]) != 0
	case 661:
		return is16Bit(int64(auxIntToInt32(r.nums[2])))
	case 662:
		return (is16Bit(int64(auxIntToInt32(r.nums[0])+auxIntToInt32(r.nums[1]))) || r.values[1].Uses == 1)
	case 663:
		return auxIntToInt32(r.nums[1]) == (-1)
	case 664:
		return uint32(auxIntToInt32(r.nums[0])) > uint32(auxIntToInt32(r.nums[1]))
	case 665:
		return uint32(auxIntToInt32(r.nums[0])) <= uint32(auxIntToInt32(r.nums[1]))
	case 666:
		return 0xff < uint32(auxIntToInt32(r.nums[0]))
	case 667:
		return 0xffff < uint32(auxIntToInt32(r.nums[0]))
	case 668:
		return uint32(auxIntToInt32(r.nums[1])) < uint32(auxIntToInt32(r.nums[0]))
	case 669:
		return uint32(auxIntToInt32(r.nums[1])) <= 31 && 0xffffffff>>uint32(auxIntToInt32(r.nums[1])) < uint32(auxIntToInt32(r.nums[0]))
	case 670:
		return auxIntToInt32(r.nums[1]) != 0
	case 671:
		return auxIntToInt32(r.nums[1]) == 0
	case 672:
		return auxIntToInt32(r.nums[0]) > auxIntToInt32(r.nums[1])
	case 673:
		return auxIntToInt32(r.nums[0]) <= auxIntToInt32(r.nums[1])
	case 674:
		return 0x7f < auxIntToInt32(r.nums[0])
	case 675:
		return auxIntToInt32(r.nums[0]) <= -0x80
	case 676:
		return 0x7fff < auxIntToInt32(r.nums[0])
	case 677:
		return auxIntToInt32(r.nums[0]) <= -0x8000
	case 678:
		return 0 <= auxIntToInt32(r.nums[0]) && uint32(auxIntToInt32(r.nums[1])) <= 31 && 0xffffffff>>uint32(auxIntToInt32(r.nums[1])) < uint32(auxIntToInt32(r.nums[0]))
	case 679:
		return auxIntToInt32(r.nums[1]) > 0
	case 680:
		return auxIntToInt32(r.nums[1]) <= 0
	case 681:
		return (auxIntToInt64(r.nums[0]) > 16 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0])) || auxToType(r.aux[0]).Alignment()%4 != 0)
	case 682:
		return uint32(auxIntToInt64(r.nums[2])) >= 16
	case 683:
		return uint32(auxIntToInt64(r.nums[2])) >= 32
	case 684:
		return uint32(auxIntToInt64(r.nums[2])) >= 8
	case 685:
		return (auxIntToInt64(r.nums[0]) > 16 || auxToType(r.aux[0]).Alignment()%4 != 0)
	case 686:
		return auxIntToInt32(r.nums[1]) >= 0
	case 687:
		return auxIntToInt32(r.nums[1]) < 0
	case 688:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+auxIntToInt64(r.nums[1])) && (r.values[2].Op != OpSB || !r.f.Config.ctxt.Flag_shared)
	case 689:
		return canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])) && is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[1]))) && (r.values[2].Op != OpSB || !r.f.Config.ctxt.Flag_shared)
	case 690:
		return auxToType(r.aux[0]).Alignment()%8 == 0
	case 691:
		return auxIntToInt64(r.nums[0]) == (24)
	case 692:
		return auxIntToInt64(r.nums[0])%8 == 0 && auxIntToInt64(r.nums[0]) >= 24 && auxIntToInt64(r.nums[0]) <= 8*128 && auxToType(r.aux[0]).Alignment()%8 == 0 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 693:
		return auxIntToInt64(r.nums[0]) > 24 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0])) || auxToType(r.aux[0]).Alignment()%8 != 0
	case 694:
		return !is32Bit(auxIntToInt64(r.nums[0]))
	case 695:
		return auxIntToInt64(r.nums[3]) != 0
	case 696:
		return auxIntToInt64(r.nums[0])%8 == 0 && auxIntToInt64(r.nums[0]) > 24 && auxIntToInt64(r.nums[0]) <= 8*128 && auxToType(r.aux[0]).Alignment()%8 == 0
	case 697:
		return auxIntToInt64(r.nums[0]) > 8*128 || auxToType(r.aux[0]).Alignment()%8 != 0
	case 698:
		return buildcfg.GOPPC64 >= 10
	case 699:
		return buildcfg.GOPPC64 <= 8
	case 700:
		return buildcfg.GOPPC64 >= 9
	case 701:
		return r.values[1].Type.IsSigned() && r.values[2].Type.IsSigned()
	case 702:
		return is32BitInt(r.types[0]) && r.types[0].IsSigned()
	case 703:
		return is32BitInt(r.types[0]) && !r.types[0].IsSigned()
	case 704:
		return is16BitInt(r.types[0]) && r.types[0].IsSigned()
	case 705:
		return is16BitInt(r.types[0]) && !r.types[0].IsSigned()
	case 706:
		return is8BitInt(r.types[0]) && r.types[0].IsSigned()
	case 707:
		return is8BitInt(r.types[0]) && !r.types[0].IsSigned()
	case 708:
		return uint64(auxIntToInt64(r.nums[2])) < 64
	case 709:
		return auxIntToInt64(r.nums[0]) > 8 && buildcfg.GOPPC64 <= 8 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 710:
		return auxIntToInt64(r.nums[0]) > 8 && auxIntToInt64(r.nums[0]) <= 64 && buildcfg.GOPPC64 >= 9
	case 711:
		return auxIntToInt64(r.nums[0]) > 8 && buildcfg.GOPPC64 >= 9 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 712:
		return buildcfg.GOPPC64 >= 9 && r.values[2].Uses == 1 && clobber(r.values[2])
	case 713:
		return is16Bit(auxIntToInt64(r.nums[2]))
	case 714:
		return r.types[3] == ((&r.f.Config.Types).UInt64)
	case 715:
		return buildcfg.GOPPC64 >= 9 && r.values[1].Uses == 1 && clobber(r.values[1])
	case 716:
		return isPPC64WordRotateMask(auxIntToInt64(r.nums[1]))
	case 717:
		return mergePPC64RShiftMask(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[2]), 32) == 0
	case 718:
		return mergePPC64AndSrwi(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[2])) != 0
	case 719:
		return mergePPC64AndSrdi(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[2])) != 0
	case 720:
		return mergePPC64AndSldi(auxIntToInt64(r.nums[1]), auxIntToInt64(r.nums[2])) != 0
	case 721:
		return isU16Bit(auxIntToInt64(r.nums[2]))
	case 722:
		return auxIntToInt64(r.nums[1])&0xFFFFFFFF == 0xFFFFFFFF
	case 723:
		return auxIntToInt64(r.nums[1]) == (0xFFFFFFFF)
	case 724:
		return isPPC64WordRotateMask(auxIntToInt64(r.nums[0]))
	case 725:
		return mergePPC64RShiftMask(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1]), 32) == 0
	case 726:
		return mergePPC64AndSrwi(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1])) != 0
	case 727:
		return mergePPC64AndSrdi(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1])) != 0
	case 728:
		return mergePPC64AndSldi(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1])) != 0
	case 729:
		return auxIntToInt64(r.nums[0])&0xFF == 0xFF
	case 730:
		return auxIntToInt64(r.nums[0]) == (0xFF)
	case 731:
		return auxIntToInt64(r.nums[0])&0xFFFF == 0xFFFF
	case 732:
		return auxIntToInt64(r.nums[0]) == (0xFFFF)
	case 733:
		return mergePPC64AndRlwinm(uint32(auxIntToInt64(r.nums[0])), auxIntToInt64(r.nums[1])) != 0
	case 734:
		return auxIntToInt64(r.nums[1]) == (63)
	case 735:
		return mergePPC64ClrlsldiSrw(int64(auxIntToInt32(r.nums[0])), auxIntToInt64(r.nums[1])) != 0
	case 736:
		return mergePPC64ClrlsldiSrd(int64(auxIntToInt32(r.nums[0])), auxIntToInt64(r.nums[1])) != 0
	case 737:
		return mergePPC64ClrlsldiRlwinm(auxIntToInt32(r.nums[0]), auxIntToInt64(r.nums[1])) != 0
	case 738:
		return is16Bit(auxIntToInt64(r.nums[1]))
	case 739:
		return isU16Bit(auxIntToInt64(r.nums[1]))
	case 740:
		return auxIntToInt64(r.nums[1]) == auxIntToInt64(r.nums[0])
	case 741:
		return uint64(auxIntToInt64(r.nums[1])) > uint64(auxIntToInt64(r.nums[0]))
	case 742:
		return uint64(auxIntToInt32(r.nums[0])) > uint64(auxIntToInt64(r.nums[1]))
	case 743:
		return int32(auxIntToInt64(r.nums[1])) == int32(auxIntToInt32(r.nums[0]))
	case 744:
		return uint32(auxIntToInt64(r.nums[1])) < uint32(auxIntToInt32(r.nums[0]))
	case 745:
		return uint32(auxIntToInt64(r.nums[1])) > uint32(auxIntToInt32(r.nums[0]))
	case 746:
		return int32(auxIntToInt64(r.nums[1])) < int32(auxIntToInt32(r.nums[0]))
	case 747:
		return int32(auxIntToInt64(r.nums[1])) > int32(auxIntToInt32(r.nums[0]))
	case 748:
		return r.values[3].Block.Func.useFMA(r.values[0])
	case 749:
		return canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])) && ((is16Bit(int64(auxIntToInt32(r.nums[0])+auxIntToInt32(r.nums[1]))) && (r.values[2].Op != OpSB || r.values[1].Uses == 1)) || (supportsPPC64PCRel() && is32Bit(int64(auxIntToInt32(r.nums[0])+auxIntToInt32(r.nums[1])))))
	case 750:
		return (is16Bit(int64(auxIntToInt32(r.nums[0]))+auxIntToInt64(r.nums[1])) || (supportsPPC64PCRel() && is32Bit(int64(auxIntToInt32(r.nums[0]))+auxIntToInt64(r.nums[1]))))
	case 751:
		return auxIntToFloat64(r.nums[1]) >= 0
	case 752:
		return auxIntToInt32(r.nums[0]) == (6)
	case 753:
		return auxIntToInt32(r.nums[0]) == (2)
	case 754:
		return auxIntToInt32(r.nums[0]) == (4)
	case 755:
		return auxIntToInt32(r.nums[0])%4 == 0
	case 756:
		return auxIntToInt32(r.nums[0])%4 == 1
	case 757:
		return auxIntToInt32(r.nums[0])%4 == 2
	case 758:
		return auxToSym(r.aux[0]) == nil && r.values[1].Uses == 1
	case 759:
		return (is16Bit(auxIntToInt64(r.nums[2])) || (buildcfg.GOPPC64 >= 10 && is32Bit(auxIntToInt64(r.nums[2]))))
	case 760:
		return (is16Bit(auxIntToInt64(r.nums[1])) || (buildcfg.GOPPC64 >= 10 && is32Bit(auxIntToInt64(r.nums[1]))))
	case 761:
		return uint64(auxIntToInt64(r.nums[1])) <= 0xFF
	case 762:
		return r.values[2].Type.Size() == 8
	case 763:
		return auxIntToInt64(r.nums[1]) >= 56
	case 764:
		return auxIntToInt64(r.nums[1]) >= 24
	case 765:
		return mergePPC64AndSrwi(0xFF, auxIntToInt64(r.nums[1])) != 0
	case 766:
		return mergePPC64AndRlwinm(0xFF, auxIntToInt64(r.nums[1])) != 0
	case 767:
		return is8BitInt(r.types[1]) && !r.types[1].IsSigned()
	case 768:
		return uint64(auxIntToInt64(r.nums[1])) <= 0x7F
	case 769:
		return auxIntToInt64(r.nums[1]) > 56
	case 770:
		return auxIntToInt64(r.nums[1]) == 56
	case 771:
		return auxIntToInt64(r.nums[1]) > 24
	case 772:
		return auxIntToInt64(r.nums[1]) == 24
	case 773:
		return is8BitInt(r.types[1]) && r.types[1].IsSigned()
	case 774:
		return auxIntToInt64(r.nums[2]) <= 8
	case 775:
		return auxIntToInt64(r.nums[2]) <= 24
	case 776:
		return auxIntToInt64(r.nums[3]) <= 8
	case 777:
		return auxIntToInt64(r.nums[3]) <= 24
	case 778:
		return ((supportsPPC64PCRel() && is32Bit(int64(auxIntToInt32(r.nums[0]))+auxIntToInt64(r.nums[1]))) || (is16Bit(int64(auxIntToInt32(r.nums[0])) + auxIntToInt64(r.nums[1]))))
	case 779:
		return auxToSym(r.aux[0]) == nil && auxIntToInt32(r.nums[0]) == 0
	case 780:
		return auxToSym(r.aux[0]) == nil && auxIntToInt32(r.nums[0]) == 0 && (r.values[1].Op == OpArgIntReg || r.values[1].Op == OpPhi)
	case 781:
		return ((is16Bit(auxIntToInt64(r.nums[2])) && auxIntToInt64(r.nums[2])%4 == 0) || (buildcfg.GOPPC64 >= 10 && is32Bit(auxIntToInt64(r.nums[2]))))
	case 782:
		return ((is16Bit(auxIntToInt64(r.nums[1])) && auxIntToInt64(r.nums[1])%4 == 0) || (buildcfg.GOPPC64 >= 10 && is32Bit(auxIntToInt64(r.nums[1]))))
	case 783:
		return uint64(auxIntToInt64(r.nums[1])) <= 0xFFFF
	case 784:
		return r.values[2].Type.Size() <= 16
	case 785:
		return auxIntToInt64(r.nums[1]) >= 48
	case 786:
		return mergePPC64AndRlwinm(0xFFFF, auxIntToInt64(r.nums[1])) != 0
	case 787:
		return (is8BitInt(r.types[1]) || is16BitInt(r.types[1])) && !r.types[1].IsSigned()
	case 788:
		return uint64(auxIntToInt64(r.nums[1])) <= 0x7FFF
	case 789:
		return auxIntToInt64(r.nums[1]) > 48
	case 790:
		return auxIntToInt64(r.nums[1]) == 48
	case 791:
		return auxIntToInt64(r.nums[1]) > 16
	case 792:
		return auxIntToInt64(r.nums[1]) == 16
	case 793:
		return (is8BitInt(r.types[1]) || is16BitInt(r.types[1])) && r.types[1].IsSigned()
	case 794:
		return uint64(auxIntToInt64(r.nums[1])) <= 0xFFFFFFFF
	case 795:
		return uint64(auxIntToInt64(r.nums[2])) <= 0xFFFFFFFF
	case 796:
		return r.values[2].Type.Size() <= 32
	case 797:
		return mergePPC64MovwzregRlwinm(auxIntToInt64(r.nums[1])) != 0
	case 798:
		return (is8BitInt(r.types[1]) || is16BitInt(r.types[1]) || is32BitInt(r.types[1])) && !r.types[1].IsSigned()
	case 799:
		return uint64(auxIntToInt64(r.nums[2])) <= 0x7FFFFFFF
	case 800:
		return auxIntToInt64(r.nums[1]) > 32
	case 801:
		return auxIntToInt64(r.nums[1]) == 32
	case 802:
		return (is8BitInt(r.types[1]) || is16BitInt(r.types[1]) || is32BitInt(r.types[1])) && r.types[1].IsSigned()
	case 803:
		return !math.IsNaN(math.Float64frombits(uint64(auxIntToInt64(r.nums[1]))))
	case 804:
		return is32Bit(-auxIntToInt64(r.nums[1]))
	case 805:
		return isU32Bit(auxIntToInt64(r.nums[2]))
	case 806:
		return mergePPC64RlwinmAnd(auxIntToInt64(r.nums[0]), 0xFFFF) != 0
	case 807:
		return mergePPC64RlwinmAnd(auxIntToInt64(r.nums[0]), uint32(auxIntToInt64(r.nums[1]))) != 0
	case 808:
		return isPPC64WordRotateMask(auxIntToInt64(r.nums[2]))
	case 809:
		return mergePPC64SldiSrw(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1])) != 0
	case 810:
		return mergePPC64SldiRlwinm(auxIntToInt64(r.nums[0]), auxIntToInt64(r.nums[1])) != 0
	case 811:
		return auxIntToInt64(r.nums[0]) < 8 && r.values[1].Uses == 1
	case 812:
		return auxIntToInt64(r.nums[0]) < 16 && r.values[1].Uses == 1
	case 813:
		return auxIntToInt64(r.nums[0]) < 32 && r.values[1].Uses == 1
	case 814:
		return r.values[1].Uses == 1 && isPPC64ValidShiftMask(auxIntToInt64(r.nums[1])) && auxIntToInt64(r.nums[0]) <= (64-getPPC64ShiftMaskLength(auxIntToInt64(r.nums[1])))
	case 815:
		return r.values[1].Uses == 1 && isPPC64ValidShiftMask(auxIntToInt64(r.nums[2])) && auxIntToInt64(r.nums[0]) <= (64-getPPC64ShiftMaskLength(auxIntToInt64(r.nums[2])))
	case 816:
		return auxIntToInt64(r.nums[0]) < 32 && buildcfg.GOPPC64 >= 9
	case 817:
		return r.values[1].Uses == 1 && auxIntToInt64(r.nums[0]) < 8
	case 818:
		return r.values[1].Uses == 1 && auxIntToInt64(r.nums[0]) < 16
	case 819:
		return r.values[1].Uses == 1 && isPPC64ValidShiftMask(auxIntToInt64(r.nums[1])) && auxIntToInt64(r.nums[0]) <= (32-getPPC64ShiftMaskLength(auxIntToInt64(r.nums[1])))
	case 820:
		return r.values[1].Uses == 1 && isPPC64ValidShiftMask(auxIntToInt64(r.nums[2])) && auxIntToInt64(r.nums[0]) <= (32-getPPC64ShiftMaskLength(auxIntToInt64(r.nums[2])))
	case 821:
		return mergePPC64RShiftMask(auxIntToInt64(r.nums[1])>>uint(auxIntToInt64(r.nums[0])), auxIntToInt64(r.nums[0]), 32) == 0
	case 822:
		return mergePPC64AndSrwi(auxIntToInt64(r.nums[1])>>uint(auxIntToInt64(r.nums[0])), auxIntToInt64(r.nums[0])) != 0
	case 823:
		return mergePPC64RShiftMask(auxIntToInt64(r.nums[2])>>uint(auxIntToInt64(r.nums[0])), auxIntToInt64(r.nums[0]), 32) == 0
	case 824:
		return mergePPC64AndSrwi(auxIntToInt64(r.nums[2])>>uint(auxIntToInt64(r.nums[0])), auxIntToInt64(r.nums[0])) != 0
	case 825:
		return is32Bit(-auxIntToInt64(r.nums[2]))
	case 826:
		return auxIntToInt64(r.nums[4]) == (0)
	case 827:
		return r.values[2].Uses <= 2
	case 828:
		return r.types[0].IsSigned()
	case 829:
		return auxIntToInt64(r.nums[0]) == (32)
	case 830:
		return buildcfg.GOPPC64 <= 8 && auxIntToInt64(r.nums[0]) < 64
	case 831:
		return auxIntToInt64(r.nums[0]) < 128 && buildcfg.GOPPC64 >= 9
	case 832:
		return supportsPPC64PCRel() && (auxIntToInt64(r.nums[1])<<30)>>30 == auxIntToInt64(r.nums[1])
	case 833:
		return r.types[0].Size() <= 2
	case 834:
		return isPPC64ValidShiftMask(auxIntToInt64(r.nums[1]))
	case 835:
		return auxIntToInt64(r.nums[1]) != 0 && isPPC64ValidShiftMask(^auxIntToInt64(r.nums[1]))
	case 836:
		return r.types[0].Size() == 4 && isPPC64WordRotateMask(auxIntToInt64(r.nums[1]))
	case 837:
		return isPPC64ValidShiftMask(auxIntToInt64(r.nums[0]))
	case 838:
		return r.values[0].Block == r.values[1].Block
	case 839:
		return int64(int16(auxIntToInt64(r.nums[1]))) == auxIntToInt64(r.nums[1]) && r.values[0].Block == r.values[1].Block
	case 840:
		return int64(uint16(auxIntToInt64(r.nums[1]))) == auxIntToInt64(r.nums[1]) && r.values[0].Block == r.values[1].Block
	case 841:
		return (auxIntToInt64(r.nums[0]) & 0xFF0000) == 0
	case 842:
		return convertPPC64RldiclAndccconst(auxIntToInt64(r.nums[0])) != 0
	case 843:
		return buildcfg.GOPPC64 <= 9
	case 844:
		return r.values[1].Type.IsSigned()
	case 845:
		return !r.values[1].Type.IsSigned()
	case 846:
		return buildcfg.GORISCV64 >= 22
	case 847:
		return auxIntToInt64(r.nums[0]) > 0 && auxIntToInt64(r.nums[0]) <= 3*8*moveSize(auxToType(r.aux[0]).Alignment(), r.f.Config) && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 848:
		return auxIntToInt64(r.nums[0]) > 3*8*moveSize(auxToType(r.aux[0]).Alignment(), r.f.Config) && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 849:
		return is32Bit(auxIntToInt64(r.nums[1])) && !r.types[1].IsPtr()
	case 850:
		return auxIntToFloat64(r.nums[2]) == (math.Inf(-1))
	case 851:
		return auxIntToFloat64(r.nums[2]) == (math.Inf(1))
	case 852:
		return auxIntToFloat64(r.nums[1]) == (-math.MaxFloat64)
	case 853:
		return auxIntToFloat64(r.nums[2]) == (math.MaxFloat64)
	case 854:
		return auxIntToFloat64(r.nums[1]) == (+0x1p-1022)
	case 855:
		return auxIntToFloat64(r.nums[2]) == (-0x1p-1022)
	case 856:
		return auxIntToFloat64(r.nums[2]) == (-math.MaxFloat64)
	case 857:
		return auxIntToFloat64(r.nums[1]) == (math.MaxFloat64)
	case 858:
		return auxIntToFloat64(r.nums[2]) == (+0x1p-1022)
	case 859:
		return auxIntToFloat64(r.nums[1]) == (-0x1p-1022)
	case 860:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[1]))) && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])) && (r.values[2].Op != OpSB || !r.f.Config.ctxt.Flag_dynlink)
	case 861:
		return is32Bit(int64(auxIntToInt32(r.nums[0])) + auxIntToInt64(r.nums[1]))
	case 862:
		return isSamePtr(r.values[1], r.values[3])
	case 863:
		return (r.values[1].Type.Size() == 8 || (r.values[1].Type.Size() == 4 && r.values[1].Type.IsSigned()))
	case 864:
		return r.values[1].Uses == 1 && is32Bit(-auxIntToInt64(r.nums[1]))
	case 865:
		return is32Bit(auxIntToInt64(r.nums[1]) << uint32(auxIntToInt64(r.nums[0])))
	case 866:
		return is12Bit(auxIntToInt64(r.nums[2]))
	case 867:
		return auxIntToInt64(r.nums[1]) >= 0 && int64(auxIntToInt64(r.nums[1])) < int64(auxIntToInt64(r.nums[0]))
	case 868:
		return auxIntToInt64(r.nums[1]) >= 0 && uint64(auxIntToInt64(r.nums[1])) < uint64(auxIntToInt64(r.nums[0]))
	case 869:
		return auxIntToInt64(r.nums[1]) >= 0 && uint64(auxIntToInt64(r.nums[1])) >= uint64(auxIntToInt64(r.nums[0]))
	case 870:
		return auxIntToInt64(r.nums[0]) <= 24*moveSize(auxToType(r.aux[0]).Alignment(), r.f.Config)
	case 871:
		return auxIntToInt64(r.nums[0]) > 24*moveSize(auxToType(r.aux[0]).Alignment(), r.f.Config)
	case 872:
		return auxIntToInt64(r.nums[0]) <= 56
	case 873:
		return auxIntToInt64(r.nums[0]) <= 48
	case 874:
		return auxIntToInt64(r.nums[0]) <= 32
	case 875:
		return (r.types[0].IsBoolean() || (is8BitInt(r.types[0]) && !r.types[0].IsSigned()))
	case 876:
		return auxIntToInt64(r.nums[0]) > 0 && auxIntToInt64(r.nums[0]) <= 256 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 877:
		return auxIntToInt64(r.nums[0]) > 256 && auxIntToInt64(r.nums[0]) <= 512 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 878:
		return auxIntToInt64(r.nums[0]) > 512 && auxIntToInt64(r.nums[0]) <= 768 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 879:
		return auxIntToInt64(r.nums[0]) > 768 && auxIntToInt64(r.nums[0]) <= 1024 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 880:
		return auxIntToInt64(r.nums[0]) > 1024 && logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 881:
		return r.values[3].Op != OpSB
	case 882:
		return r.values[3].Op != OpSB && is20Bit(int64(auxIntToInt32(r.nums[2]))) && canMergeLoadClobber(r.values[0], r.values[2], r.values[1]) && clobber(r.values[2])
	case 883:
		return auxIntToInt16(r.nums[4]) == (-1)
	case 884:
		return auxIntToInt64(r.nums[7]) == (0)
	case 885:
		return auxIntToInt64(r.nums[8]) == (0)
	case 886:
		return int32(auxIntToInt32(r.nums[0])) == 0
	case 887:
		return r.values[3].Op != OpSB && is20Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[2])))
	case 888:
		return r.values[3].Op != OpSB && is20Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[2]))) && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[2]))
	case 889:
		return ((auxIntToInt32(r.nums[0])+auxIntToInt32(r.nums[1]))&1 == 0) && is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[1])))
	case 890:
		return r.values[2].Op != OpSB && is20Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[1])))
	case 891:
		return is20Bit(int64(auxIntToInt32(r.nums[0])) + int64(auxIntToInt32(r.nums[1])))
	case 892:
		return isSamePtr(r.values[2], r.values[4])
	case 893:
		return s390x.NewRotateParams(0, 63, 0).OutMerge(uint64(auxIntToInt64(r.nums[2]))) != nil
	case 894:
		return is32Bit(auxIntToInt64(r.nums[2])) && auxIntToInt64(r.nums[2]) < 0
	case 895:
		return is32Bit(auxIntToInt64(r.nums[2])) && auxIntToInt64(r.nums[2]) >= 0
	case 896:
		return auxIntToInt32(r.nums[0]) == (0x00ff)
	case 897:
		return auxIntToInt32(r.nums[0]) == (0xffff)
	case 898:
		return isU32Bit(auxIntToInt64(r.nums[1]))
	case 899:
		return uint64(auxIntToInt64(r.nums[1])) == uint64(auxIntToInt32(r.nums[0]))
	case 900:
		return uint64(auxIntToInt64(r.nums[1])) < uint64(auxIntToInt32(r.nums[0]))
	case 901:
		return uint64(auxIntToInt64(r.nums[1])) > uint64(auxIntToInt32(r.nums[0]))
	case 902:
		return auxIntToUint8(r.nums[1]) > 0 && auxIntToUint8(r.nums[1]) < 64 && (1<<uint(64-auxIntToUint8(r.nums[1]))) <= uint64(auxIntToInt32(r.nums[0]))
	case 903:
		return auxToS390xRotateParams(r.aux[1]).OutMask() < uint64(uint32(auxIntToInt32(r.nums[0])))
	case 904:
		return int32(auxIntToInt32(r.nums[2])) >= 0
	case 905:
		return uint32(auxIntToInt64(r.nums[1])) == uint32(auxIntToInt32(r.nums[0]))
	case 906:
		return auxIntToUint8(r.nums[1]) > 0 && auxIntToUint8(r.nums[1]) < 32 && (1<<uint(32-auxIntToUint8(r.nums[1]))) <= uint32(auxIntToInt32(r.nums[0]))
	case 907:
		return auxIntToUint8(r.nums[1]) > 0 && auxIntToInt32(r.nums[0]) < 0
	case 908:
		return int32(auxIntToInt32(r.nums[1])) >= 0 && int32(auxIntToInt32(r.nums[1])) < int32(auxIntToInt32(r.nums[0]))
	case 909:
		return auxIntToUint8(r.nums[1]) > 0 && auxIntToInt32(r.nums[0]) >= 0
	case 910:
		return auxIntToInt64(r.nums[1]) < int64(auxIntToInt32(r.nums[0]))
	case 911:
		return auxIntToInt64(r.nums[1]) > int64(auxIntToInt32(r.nums[0]))
	case 912:
		return auxIntToInt32(r.nums[0]) > 0 && auxToS390xRotateParams(r.aux[1]).OutMask() < uint64(auxIntToInt32(r.nums[0]))
	case 913:
		return int32(auxIntToInt32(r.nums[2])) >= 0 && auxIntToInt32(r.nums[0]) >= 0
	case 914:
		return !math.Signbit(auxIntToFloat64(r.nums[2]))
	case 915:
		return math.Signbit(auxIntToFloat64(r.nums[2]))
	case 916:
		return auxIntToFloat64(r.nums[2]) == (0.0)
	case 917:
		return auxIntToFloat64(r.nums[1]) == (0.0)
	case 918:
		return auxIntToFloat32(r.nums[2]) == (0.0)
	case 919:
		return auxIntToFloat32(r.nums[1]) == (0.0)
	case 920:
		return auxToS390xRotateParams(r.aux[1]) == s390x.NewRotateParams(1, 63, 0)
	case 921:
		return auxIntToInt64(r.nums[2]) == (-1 << 63)
	case 922:
		return auxToS390xCCMask(r.aux[0])&s390x.Equal != 0
	case 923:
		return auxToS390xCCMask(r.aux[0])&s390x.Less != 0
	case 924:
		return auxToS390xCCMask(r.aux[0])&s390x.Greater != 0
	case 925:
		return auxToS390xCCMask(r.aux[0])&s390x.Unordered != 0
	case 926:
		return auxToS390xCCMask(r.aux[0])&s390x.Equal == 0
	case 927:
		return auxToS390xCCMask(r.aux[0])&s390x.Less == 0
	case 928:
		return auxToS390xCCMask(r.aux[0])&s390x.Greater == 0
	case 929:
		return auxToS390xCCMask(r.aux[0])&s390x.Unordered == 0
	case 930:
		return r.block == r.values[2].Block
	case 931:
		return (!r.values[1].Type.IsSigned() || r.values[1].Type.Size() > 1)
	case 932:
		return !r.types[1].IsSigned() && r.types[1].Size() == 1
	case 933:
		return int64(uint8(auxIntToInt64(r.nums[2]))) == auxIntToInt64(r.nums[2]) && int64(uint8(auxIntToInt64(r.nums[3]))) == auxIntToInt64(r.nums[3]) && (!r.values[1].Type.IsSigned() || r.values[1].Type.Size() > 1)
	case 934:
		return auxToS390xRotateParams(r.aux[1]).OutMerge(0x000000ff) != nil
	case 935:
		return (r.values[1].Type.IsSigned() || r.values[1].Type.Size() == 8)
	case 936:
		return r.types[1].IsSigned() && r.types[1].Size() == 1
	case 937:
		return int8(auxIntToInt32(r.nums[1])) >= 0
	case 938:
		return is20Bit(int64(auxIntToInt32(r.nums[0]))) && r.values[1].Op != OpSB
	case 939:
		return is20Bit(auxIntToValAndOff(r.nums[0]).Off64() + int64(auxIntToInt32(r.nums[1])))
	case 940:
		return r.values[2].Op != OpSB && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])) && auxIntToValAndOff(r.nums[0]).canAdd32(auxIntToInt32(r.nums[1]))
	case 941:
		return is20Bit(int64(auxIntToInt32(r.nums[0])) + int64(auxIntToInt32(r.nums[2])))
	case 942:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[1]))) && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])) && (r.values[2].Op != OpSB || (r.types[1].IsPtr() && r.types[1].Elem().Alignment()%8 == 0 && (auxIntToInt32(r.nums[0])+auxIntToInt32(r.nums[1]))%8 == 0))
	case 943:
		return is16Bit(auxIntToInt64(r.nums[2])) && isU12Bit(int64(auxIntToInt32(r.nums[0]))) && r.values[1].Op != OpSB
	case 944:
		return auxIntToInt32(r.nums[3]) == (auxIntToInt32(r.nums[0]) - 8)
	case 945:
		return r.values[1].Op != OpSB && r.values[3].Uses == 1 && is20Bit(int64(auxIntToInt32(r.nums[0]))-8) && setPos(r.values[0], r.values[3].Pos) && clobber(r.values[3])
	case 946:
		return auxIntToInt32(r.nums[3]) == (auxIntToInt32(r.nums[0]) - 16)
	case 947:
		return r.values[3].Uses == 1 && is20Bit(int64(auxIntToInt32(r.nums[0]))-16) && setPos(r.values[0], r.values[3].Pos) && clobber(r.values[3])
	case 948:
		return auxIntToInt32(r.nums[3]) == (auxIntToInt32(r.nums[0]) - 24)
	case 949:
		return r.values[3].Uses == 1 && is20Bit(int64(auxIntToInt32(r.nums[0]))-24) && setPos(r.values[0], r.values[3].Pos) && clobber(r.values[3])
	case 950:
		return isU12Bit(auxIntToValAndOff(r.nums[0]).Off64() + int64(auxIntToInt32(r.nums[1])))
	case 951:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[1]))) && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])) && (r.values[2].Op != OpSB || (r.types[1].IsPtr() && r.types[1].Elem().Alignment()%2 == 0 && (auxIntToInt32(r.nums[0])+auxIntToInt32(r.nums[1]))%2 == 0))
	case 952:
		return (!r.values[1].Type.IsSigned() || r.values[1].Type.Size() > 2)
	case 953:
		return !r.types[1].IsSigned() && r.types[1].Size() <= 2
	case 954:
		return auxToS390xRotateParams(r.aux[1]).OutMerge(0x0000ffff) != nil
	case 955:
		return r.types[1].IsSigned() && r.types[1].Size() <= 2
	case 956:
		return int16(auxIntToInt32(r.nums[1])) >= 0
	case 957:
		return isU12Bit(int64(auxIntToInt32(r.nums[0]))) && r.values[1].Op != OpSB
	case 958:
		return is32Bit(int64(auxIntToInt32(r.nums[0]))+int64(auxIntToInt32(r.nums[1]))) && canMergeSym(auxToSym(r.aux[0]), auxToSym(r.aux[1])) && (r.values[2].Op != OpSB || (r.types[1].IsPtr() && r.types[1].Elem().Alignment()%4 == 0 && (auxIntToInt32(r.nums[0])+auxIntToInt32(r.nums[1]))%4 == 0))
	case 959:
		return (!r.values[1].Type.IsSigned() || r.values[1].Type.Size() > 4)
	case 960:
		return !r.types[1].IsSigned() && r.types[1].Size() <= 4
	case 961:
		return auxToS390xRotateParams(r.aux[1]).OutMerge(0xffffffff) != nil
	case 962:
		return r.types[1].IsSigned() && r.types[1].Size() <= 4
	case 963:
		return auxIntToInt32(r.nums[3]) == (auxIntToInt32(r.nums[0]) - 4)
	case 964:
		return r.values[1].Op != OpSB && r.values[3].Uses == 1 && is20Bit(int64(auxIntToInt32(r.nums[0]))-4) && setPos(r.values[0], r.values[3].Pos) && clobber(r.values[3])
	case 965:
		return r.values[3].Uses == 1 && is20Bit(int64(auxIntToInt32(r.nums[0]))-8) && setPos(r.values[0], r.values[3].Pos) && clobber(r.values[3])
	case 966:
		return auxIntToInt32(r.nums[3]) == (auxIntToInt32(r.nums[0]) - 12)
	case 967:
		return r.values[3].Uses == 1 && is20Bit(int64(auxIntToInt32(r.nums[0]))-12) && setPos(r.values[0], r.values[3].Pos) && clobber(r.values[3])
	case 968:
		return isPowerOfTwo(auxIntToInt32(r.nums[0]) & (auxIntToInt32(r.nums[0]) - 1))
	case 969:
		return isPowerOfTwo(auxIntToInt32(r.nums[0]) + (auxIntToInt32(r.nums[0]) &^ (auxIntToInt32(r.nums[0]) - 1)))
	case 970:
		return isPowerOfTwo(-auxIntToInt32(r.nums[0]) + (-auxIntToInt32(r.nums[0]) &^ (-auxIntToInt32(r.nums[0]) - 1)))
	case 971:
		return auxIntToInt64(r.nums[1]) == (-1 << 63)
	case 972:
		return auxToS390xRotateParams(r.aux[1]) == s390x.NewRotateParams(0, 0, 0)
	case 973:
		return auxIntToInt64(r.nums[2]) >= 0 && auxToS390xRotateParams(r.aux[1]) == s390x.NewRotateParams(0, 0, 0)
	case 974:
		return auxToS390xRotateParams(r.aux[0]).InMerge(0xffffffff) != nil
	case 975:
		return auxToS390xRotateParams(r.aux[0]).InMerge(0x0000ffff) != nil
	case 976:
		return auxToS390xRotateParams(r.aux[0]).InMerge(0x000000ff) != nil
	case 977:
		return auxToS390xRotateParams(r.aux[0]).InMerge(^uint64(0)<<auxIntToUint8(r.nums[1])) != nil
	case 978:
		return auxToS390xRotateParams(r.aux[0]).InMerge(^uint64(0)>>auxIntToUint8(r.nums[1])) != nil
	case 979:
		return auxToS390xRotateParams(r.aux[0]).InMerge(auxToS390xRotateParams(r.aux[1]).OutMask()) != nil
	case 980:
		return auxToS390xRotateParams(r.aux[0]).End == 63 && auxToS390xRotateParams(r.aux[0]).Start == -auxToS390xRotateParams(r.aux[0]).Amount&63
	case 981:
		return auxToS390xRotateParams(r.aux[0]).Start == 0 && auxToS390xRotateParams(r.aux[0]).End == 63-auxToS390xRotateParams(r.aux[0]).Amount
	case 982:
		return auxToS390xRotateParams(r.aux[0]).Start == auxToS390xRotateParams(r.aux[0]).End && (auxToS390xRotateParams(r.aux[0]).Start+auxToS390xRotateParams(r.aux[0]).Amount)&63 <= auxIntToUint8(r.nums[1])
	case 983:
		return auxToS390xRotateParams(r.aux[0]) == s390x.NewRotateParams(56, 63, 0)
	case 984:
		return auxToS390xRotateParams(r.aux[0]) == s390x.NewRotateParams(48, 63, 0)
	case 985:
		return auxToS390xRotateParams(r.aux[0]) == s390x.NewRotateParams(32, 63, 0)
	case 986:
		return auxToS390xRotateParams(r.aux[0]) == s390x.NewRotateParams(1, 63, 0)
	case 987:
		return auxToS390xRotateParams(r.aux[2]).Amount == 0 && auxToS390xRotateParams(r.aux[2]).OutMask()&63 == 63
	case 988:
		return s390x.NewRotateParams(0, 63-auxIntToUint8(r.nums[0]), auxIntToUint8(r.nums[0])).InMerge(auxToS390xRotateParams(r.aux[1]).OutMask()) != nil
	case 989:
		return auxIntToInt64(r.nums[2])&32 == 0
	case 990:
		return auxIntToInt64(r.nums[1])&32 != 0
	case 991:
		return auxIntToInt64(r.nums[2])&32 != 0
	case 992:
		return s390x.NewRotateParams(auxIntToUint8(r.nums[0]), 63, -auxIntToUint8(r.nums[0])&63).InMerge(auxToS390xRotateParams(r.aux[1]).OutMask()) != nil
	case 993:
		return auxIntToInt32(r.nums[4]) == (auxIntToInt32(r.nums[0]) - 8)
	case 994:
		return auxToSym(r.aux[4]) == (auxToSym(r.aux[0]))
	case 995:
		return r.values[4].Uses == 1 && is20Bit(int64(auxIntToInt32(r.nums[0]))-8) && setPos(r.values[0], r.values[4].Pos) && clobber(r.values[4])
	case 996:
		return auxIntToUint8(r.nums[2]) == (32)
	case 997:
		return auxIntToInt32(r.nums[4]) == (auxIntToInt32(r.nums[0]) - 16)
	case 998:
		return r.values[4].Uses == 1 && is20Bit(int64(auxIntToInt32(r.nums[0]))-16) && setPos(r.values[0], r.values[4].Pos) && clobber(r.values[4])
	case 999:
		return auxIntToInt64(r.nums[9]) == (0)
	case 1000:
		return auxIntToInt64(r.nums[10]) == (0)
	case 1001:
		return is32Bit(-int64(auxIntToInt32(r.nums[0])) - int64(auxIntToInt32(r.nums[1])))
	case 1002:
		return uint64(auxIntToInt64(r.nums[2])+int64(auxIntToInt16(r.nums[1]))) >= uint64(auxIntToInt64(r.nums[2])) && auxIntToInt64(r.nums[2])+int64(auxIntToInt16(r.nums[1])) == 0
	case 1003:
		return uint64(auxIntToInt64(r.nums[2])+int64(auxIntToInt16(r.nums[1]))) >= uint64(auxIntToInt64(r.nums[2])) && auxIntToInt64(r.nums[2])+int64(auxIntToInt16(r.nums[1])) != 0
	case 1004:
		return uint64(auxIntToInt64(r.nums[3])) <= uint64(auxIntToInt64(r.nums[2])) && auxIntToInt64(r.nums[2])-auxIntToInt64(r.nums[3]) == 0
	case 1005:
		return uint64(auxIntToInt64(r.nums[3])) <= uint64(auxIntToInt64(r.nums[2])) && auxIntToInt64(r.nums[2])-auxIntToInt64(r.nums[3]) != 0
	case 1006:
		return auxIntToInt64(r.nums[0]) > 0 && auxIntToInt64(r.nums[0]) <= 1024
	case 1007:
		return auxIntToInt64(r.nums[0]) > 1024
	case 1008:
		return auxIntToInt32(r.nums[1]) == int32(int8(auxIntToInt32(r.nums[1])))
	case 1009:
		return auxIntToInt32(r.nums[1]) == int32(uint8(auxIntToInt32(r.nums[1])))
	case 1010:
		return auxToS390xCCMask(r.aux[0]) == (s390x.Less)
	case 1011:
		return auxIntToInt32(r.nums[1]) == (-129)
	case 1012:
		return auxToS390xCCMask(r.aux[0]) == (s390x.LessOrEqual)
	case 1013:
		return auxToS390xCCMask(r.aux[0]) == (s390x.Greater)
	case 1014:
		return auxToS390xCCMask(r.aux[0]) == (s390x.GreaterOrEqual)
	case 1015:
		return auxIntToInt32(r.nums[1]) == (256)
	case 1016:
		return auxIntToInt32(r.nums[1]) == int32(uint8(auxIntToInt32(r.nums[1]))) && (auxToS390xCCMask(r.aux[0]) == s390x.Equal || auxToS390xCCMask(r.aux[0]) == s390x.LessOrGreater)
	case 1017:
		return auxIntToInt32(r.nums[1]) == int32(int8(auxIntToInt32(r.nums[1]))) && (auxToS390xCCMask(r.aux[0]) == s390x.Equal || auxToS390xCCMask(r.aux[0]) == s390x.LessOrGreater)
	case 1018:
		return auxToS390xCCMask(r.aux[0])&s390x.Equal != 0 && int64(auxIntToInt64(r.nums[1])) == int64(auxIntToInt8(r.nums[0]))
	case 1019:
		return auxToS390xCCMask(r.aux[0])&s390x.Less != 0 && int64(auxIntToInt64(r.nums[1])) < int64(auxIntToInt8(r.nums[0]))
	case 1020:
		return auxToS390xCCMask(r.aux[0])&s390x.Greater != 0 && int64(auxIntToInt64(r.nums[1])) > int64(auxIntToInt8(r.nums[0]))
	case 1021:
		return auxToS390xCCMask(r.aux[0])&s390x.Equal == 0 && int64(auxIntToInt64(r.nums[1])) == int64(auxIntToInt8(r.nums[0]))
	case 1022:
		return auxToS390xCCMask(r.aux[0])&s390x.Less == 0 && int64(auxIntToInt64(r.nums[1])) < int64(auxIntToInt8(r.nums[0]))
	case 1023:
		return auxToS390xCCMask(r.aux[0])&s390x.Greater == 0 && int64(auxIntToInt64(r.nums[1])) > int64(auxIntToInt8(r.nums[0]))
	case 1024:
		return auxToS390xCCMask(r.aux[0]) == (s390x.Equal)
	case 1025:
		return auxToS390xCCMask(r.aux[0]) == (s390x.LessOrGreater)
	case 1026:
		return is8Bit(auxIntToInt64(r.nums[2]))
	case 1027:
		return is8Bit(auxIntToInt64(r.nums[1]))
	case 1028:
		return !is8Bit(auxIntToInt64(r.nums[2])) && is32Bit(auxIntToInt64(r.nums[2]))
	case 1029:
		return !is8Bit(auxIntToInt64(r.nums[1])) && is32Bit(auxIntToInt64(r.nums[1]))
	case 1030:
		return r.values[1] == r.values[2] && auxToS390xCCMask(r.aux[0])&s390x.Equal != 0
	case 1031:
		return r.values[1] == r.values[2] && auxToS390xCCMask(r.aux[0])&s390x.Equal == 0
	case 1032:
		return auxToS390xCCMask(r.aux[0])&s390x.Equal != 0 && int32(auxIntToInt64(r.nums[1])) == int32(auxIntToInt8(r.nums[0]))
	case 1033:
		return auxToS390xCCMask(r.aux[0])&s390x.Less != 0 && int32(auxIntToInt64(r.nums[1])) < int32(auxIntToInt8(r.nums[0]))
	case 1034:
		return auxToS390xCCMask(r.aux[0])&s390x.Greater != 0 && int32(auxIntToInt64(r.nums[1])) > int32(auxIntToInt8(r.nums[0]))
	case 1035:
		return auxToS390xCCMask(r.aux[0])&s390x.Equal == 0 && int32(auxIntToInt64(r.nums[1])) == int32(auxIntToInt8(r.nums[0]))
	case 1036:
		return auxToS390xCCMask(r.aux[0])&s390x.Less == 0 && int32(auxIntToInt64(r.nums[1])) < int32(auxIntToInt8(r.nums[0]))
	case 1037:
		return auxToS390xCCMask(r.aux[0])&s390x.Greater == 0 && int32(auxIntToInt64(r.nums[1])) > int32(auxIntToInt8(r.nums[0]))
	case 1038:
		return auxToS390xCCMask(r.aux[0])&s390x.Equal != 0 && uint64(auxIntToInt64(r.nums[1])) == uint64(auxIntToUint8(r.nums[0]))
	case 1039:
		return auxToS390xCCMask(r.aux[0])&s390x.Less != 0 && uint64(auxIntToInt64(r.nums[1])) < uint64(auxIntToUint8(r.nums[0]))
	case 1040:
		return auxToS390xCCMask(r.aux[0])&s390x.Greater != 0 && uint64(auxIntToInt64(r.nums[1])) > uint64(auxIntToUint8(r.nums[0]))
	case 1041:
		return auxToS390xCCMask(r.aux[0])&s390x.Equal == 0 && uint64(auxIntToInt64(r.nums[1])) == uint64(auxIntToUint8(r.nums[0]))
	case 1042:
		return auxToS390xCCMask(r.aux[0])&s390x.Less == 0 && uint64(auxIntToInt64(r.nums[1])) < uint64(auxIntToUint8(r.nums[0]))
	case 1043:
		return auxToS390xCCMask(r.aux[0])&s390x.Greater == 0 && uint64(auxIntToInt64(r.nums[1])) > uint64(auxIntToUint8(r.nums[0]))
	case 1044:
		return auxIntToUint8(r.nums[0]) == (1)
	case 1045:
		return isU8Bit(auxIntToInt64(r.nums[2]))
	case 1046:
		return isU8Bit(auxIntToInt64(r.nums[1]))
	case 1047:
		return !isU8Bit(auxIntToInt64(r.nums[2])) && isU32Bit(auxIntToInt64(r.nums[2]))
	case 1048:
		return !isU8Bit(auxIntToInt64(r.nums[1])) && isU32Bit(auxIntToInt64(r.nums[1]))
	case 1049:
		return int32(auxIntToInt64(r.nums[3])) != 0
	case 1050:
		return auxToS390xCCMask(r.aux[0])&s390x.Equal != 0 && uint32(auxIntToInt64(r.nums[1])) == uint32(auxIntToUint8(r.nums[0]))
	case 1051:
		return auxToS390xCCMask(r.aux[0])&s390x.Less != 0 && uint32(auxIntToInt64(r.nums[1])) < uint32(auxIntToUint8(r.nums[0]))
	case 1052:
		return auxToS390xCCMask(r.aux[0])&s390x.Greater != 0 && uint32(auxIntToInt64(r.nums[1])) > uint32(auxIntToUint8(r.nums[0]))
	case 1053:
		return auxToS390xCCMask(r.aux[0])&s390x.Equal == 0 && uint32(auxIntToInt64(r.nums[1])) == uint32(auxIntToUint8(r.nums[0]))
	case 1054:
		return auxToS390xCCMask(r.aux[0])&s390x.Less == 0 && uint32(auxIntToInt64(r.nums[1])) < uint32(auxIntToUint8(r.nums[0]))
	case 1055:
		return auxToS390xCCMask(r.aux[0])&s390x.Greater == 0 && uint32(auxIntToInt64(r.nums[1])) > uint32(auxIntToUint8(r.nums[0]))
	case 1056:
		return r.types[0].Size() == 8
	case 1057:
		return r.types[0].Size() == 4 && !r.types[0].IsSigned()
	case 1058:
		return r.types[0].Size() == 4 && r.types[0].IsSigned()
	case 1059:
		return r.types[0].Size() == 2 && !r.types[0].IsSigned()
	case 1060:
		return r.types[0].Size() == 2 && r.types[0].IsSigned()
	case 1061:
		return r.types[0].Size() == 1 && !r.types[0].IsSigned()
	case 1062:
		return r.types[0].Size() == 1 && r.types[0].IsSigned()
	case 1063:
		return auxIntToInt64(r.nums[0]) > 8 && auxIntToInt64(r.nums[0]) < 16
	case 1064:
		return logLargeCopy(r.values[0], auxIntToInt64(r.nums[0]))
	case 1065:
		return is64BitFloat(auxToType(r.aux[0]))
	case 1066:
		return is32BitFloat(auxToType(r.aux[0]))
	case 1067:
		return auxToType(r.aux[0]).Size() == 8
	case 1068:
		return auxToType(r.aux[0]).Size() == 4
	case 1069:
		return r.values[2].Op != OpWasmF64Const
	case 1070:
		return !math.IsNaN(auxIntToFloat64(r.nums[1]) * auxIntToFloat64(r.nums[2]))
	case 1071:
		return r.values[2].Op != OpWasmI64Const
	case 1072:
		return isU32Bit(auxIntToInt64(r.nums[0]) + int64(auxIntToInt32(r.nums[1])))
	case 1073:
		return isU32Bit(auxIntToInt64(r.nums[0]))
	case 1074:
		return auxIntToInt64(r.nums[1]) != auxIntToInt64(r.nums[2])
	case 1075:
		return isU32Bit(auxIntToInt64(r.nums[0]) + auxIntToInt64(r.nums[1]))
	case 1076:
		return symIsRO(auxToSym(r.aux[1])) && isU32Bit(auxIntToInt64(r.nums[0])+int64(auxIntToInt32(r.nums[1])))
	case 1077:
		return auxIntToInt64(r.nums[0])%8 != 0 && auxIntToInt64(r.nums[0]) > 8 && auxIntToInt64(r.nums[0]) < 32
	case 1078:
		return r.values[1].Type.IsPtrShaped()
	case 1079:
		return r.types[1].IsComplex() && r.types[1].Size() == 8
	case 1080:
		return r.types[1].IsComplex() && r.types[1].Size() == 16
	case 1081:
		return r.values[2].Op != OpStructMake && r.values[2].Op != OpArrayMake1
	case 1082:
		return r.types[1].IsInterface()
	case 1083:
		return r.types[0].IsComplex() && r.types[0].Size() == 8
	case 1084:
		return r.types[0].IsComplex() && r.types[0].Size() == 16
	case 1085:
		return r.types[0].IsString()
	case 1086:
		return r.types[0].IsSlice()
	case 1087:
		return r.types[0].IsInterface()
	case 1088:
		return r.types[1].IsSlice()
	case 1089:
		return auxToType(r.aux[0]).Size() == 0
	case 1090:
		return r.types[1].IsString()
	case 1091:
		return r.values[0].Type.Size() > 0
	case 1092:
		return r.values[0].Type.Size() == 0
	case 1093:
		return is64BitInt(r.values[0].Type) && !r.f.Config.BigEndian && r.values[0].Type.IsSigned() && !(r.block.Func.pass.name == "decompose builtin")
	case 1094:
		return is64BitInt(r.values[0].Type) && !r.f.Config.BigEndian && !r.values[0].Type.IsSigned() && !(r.block.Func.pass.name == "decompose builtin")
	case 1095:
		return is64BitInt(r.values[0].Type) && r.f.Config.BigEndian && r.values[0].Type.IsSigned() && !(r.block.Func.pass.name == "decompose builtin")
	case 1096:
		return is64BitInt(r.values[0].Type) && r.f.Config.BigEndian && !r.values[0].Type.IsSigned() && !(r.block.Func.pass.name == "decompose builtin")
	case 1097:
		return !r.types[0].IsSigned()
	case 1098:
		return is64BitInt(r.types[0]) && !r.f.Config.BigEndian && r.types[0].IsSigned()
	case 1099:
		return is64BitInt(r.types[0]) && !r.f.Config.BigEndian && !r.types[0].IsSigned()
	case 1100:
		return is64BitInt(r.types[0]) && r.f.Config.BigEndian && r.types[0].IsSigned()
	case 1101:
		return is64BitInt(r.types[0]) && r.f.Config.BigEndian && !r.types[0].IsSigned()
	case 1102:
		return r.values[3].Op != OpConst32
	case 1103:
		return auxIntToInt32(r.nums[3]) == 0
	case 1104:
		return auxIntToInt64(r.nums[2])&63 == 0
	case 1105:
		return auxIntToInt16(r.nums[2])&63 == 0
	case 1106:
		return auxIntToInt8(r.nums[2])&63 == 0
	case 1107:
		return auxIntToInt64(r.nums[2])&63 == 32
	case 1108:
		return auxIntToInt32(r.nums[2])&63 == 32
	case 1109:
		return auxIntToInt16(r.nums[2])&63 == 32
	case 1110:
		return auxIntToInt8(r.nums[2])&63 == 32
	case 1111:
		return 0 < auxIntToInt64(r.nums[2])&63 && auxIntToInt64(r.nums[2])&63 < 32
	case 1112:
		return 0 < auxIntToInt32(r.nums[2])&63 && auxIntToInt32(r.nums[2])&63 < 32
	case 1113:
		return 0 < auxIntToInt16(r.nums[2])&63 && auxIntToInt16(r.nums[2])&63 < 32
	case 1114:
		return 0 < auxIntToInt8(r.nums[2])&63 && auxIntToInt8(r.nums[2])&63 < 32
	case 1115:
		return 32 < auxIntToInt64(r.nums[2])&63 && auxIntToInt64(r.nums[2])&63 < 64
	case 1116:
		return 32 < auxIntToInt32(r.nums[2])&63 && auxIntToInt32(r.nums[2])&63 < 64
	case 1117:
		return 32 < auxIntToInt16(r.nums[2])&63 && auxIntToInt16(r.nums[2])&63 < 64
	case 1118:
		return 32 < auxIntToInt8(r.nums[2])&63 && auxIntToInt8(r.nums[2])&63 < 64
	case 1119:
		return auxToType(r.aux[0]).Size() == 8 && !r.f.Config.BigEndian
	case 1120:
		return auxToType(r.aux[0]).Size() == 8 && r.f.Config.BigEndian
	case 1121:
		return auxIntToInt16(r.nums[4]) == (auxIntToInt16(r.nums[6]))
	case 1122:
		return r.values[1].Op != OpConst64 && isPowerOfTwo(auxIntToInt16(r.nums[6]))
	case 1123:
		return r.values[3].Uses == 1 && r.values[1].Op != OpConst16 && udivisibleOK16(auxIntToInt16(r.nums[6]))
	case 1124:
		return r.values[3].Uses == 1 && r.values[1].Op != OpConst16 && sdivisibleOK16(auxIntToInt16(r.nums[6]))
	case 1125:
		return auxIntToInt32(r.nums[4]) == (auxIntToInt32(r.nums[6]))
	case 1126:
		return r.values[1].Op != OpConst64 && isPowerOfTwo(auxIntToInt32(r.nums[6]))
	case 1127:
		return r.values[3].Uses == 1 && r.values[1].Op != OpConst32 && udivisibleOK32(auxIntToInt32(r.nums[6]))
	case 1128:
		return r.values[3].Uses == 1 && r.values[1].Op != OpConst32 && sdivisibleOK32(auxIntToInt32(r.nums[6]))
	case 1129:
		return auxIntToInt64(r.nums[4]) == (auxIntToInt64(r.nums[6]))
	case 1130:
		return r.values[1].Op != OpConst64 && isPowerOfTwo(auxIntToInt64(r.nums[6]))
	case 1131:
		return r.values[3].Uses == 1 && r.values[1].Op != OpConst64 && udivisibleOK64(auxIntToInt64(r.nums[6]))
	case 1132:
		return r.values[3].Uses == 1 && r.values[1].Op != OpConst64 && sdivisibleOK64(auxIntToInt64(r.nums[6]))
	case 1133:
		return auxIntToInt8(r.nums[4]) == (auxIntToInt8(r.nums[6]))
	case 1134:
		return r.values[1].Op != OpConst64 && isPowerOfTwo(auxIntToInt8(r.nums[6]))
	case 1135:
		return r.values[3].Uses == 1 && r.values[1].Op != OpConst8 && udivisibleOK8(auxIntToInt8(r.nums[6]))
	case 1136:
		return r.values[3].Uses == 1 && r.values[1].Op != OpConst8 && sdivisibleOK8(auxIntToInt8(r.nums[6]))
	case 1137:
		return isPowerOfTwo(auxIntToInt16(r.nums[2]))
	case 1138:
		return smagicOK16(auxIntToInt16(r.nums[2]))
	case 1139:
		return r.types[0].IsSigned() && smagicOK16(auxIntToInt16(r.nums[2]))
	case 1140:
		return umagicOK16(auxIntToInt16(r.nums[2])) && r.f.Config.RegSize == 8
	case 1141:
		return umagicOK16(auxIntToInt16(r.nums[2])) && umagic16(auxIntToInt16(r.nums[2])).m&1 == 0
	case 1142:
		return umagicOK16(auxIntToInt16(r.nums[2])) && r.f.Config.RegSize == 4 && auxIntToInt16(r.nums[2])&1 == 0
	case 1143:
		return umagicOK16(auxIntToInt16(r.nums[2])) && r.f.Config.RegSize == 4
	case 1144:
		return smagicOK32(auxIntToInt32(r.nums[2])) && r.f.Config.RegSize == 8
	case 1145:
		return smagicOK32(auxIntToInt32(r.nums[2])) && r.f.Config.RegSize == 4 && smagic32(auxIntToInt32(r.nums[2])).m&1 == 0
	case 1146:
		return smagicOK32(auxIntToInt32(r.nums[2])) && r.f.Config.RegSize == 4 && smagic32(auxIntToInt32(r.nums[2])).m&1 != 0
	case 1147:
		return r.types[0].IsSigned() && smagicOK32(auxIntToInt32(r.nums[2])) && r.f.Config.RegSize == 8
	case 1148:
		return r.types[0].IsSigned() && smagicOK32(auxIntToInt32(r.nums[2])) && r.f.Config.RegSize == 4
	case 1149:
		return umagicOK32(auxIntToInt32(r.nums[2])) && umagic32(auxIntToInt32(r.nums[2])).m&1 == 0 && r.f.Config.RegSize == 8
	case 1150:
		return umagicOK32(auxIntToInt32(r.nums[2])) && umagic32(auxIntToInt32(r.nums[2])).m&1 == 0 && r.f.Config.RegSize == 4
	case 1151:
		return umagicOK32(auxIntToInt32(r.nums[2])) && r.f.Config.RegSize == 8 && auxIntToInt32(r.nums[2])&1 == 0
	case 1152:
		return umagicOK32(auxIntToInt32(r.nums[2])) && r.f.Config.RegSize == 4 && auxIntToInt32(r.nums[2])&1 == 0
	case 1153:
		return umagicOK32(auxIntToInt32(r.nums[2])) && r.f.Config.RegSize == 8
	case 1154:
		return umagicOK32(auxIntToInt32(r.nums[2])) && r.f.Config.RegSize == 4
	case 1155:
		return smagicOK64(auxIntToInt64(r.nums[2])) && smagic64(auxIntToInt64(r.nums[2])).m&1 == 0
	case 1156:
		return smagicOK64(auxIntToInt64(r.nums[2])) && smagic64(auxIntToInt64(r.nums[2])).m&1 != 0
	case 1157:
		return r.types[0].IsSigned() && smagicOK64(auxIntToInt64(r.nums[2]))
	case 1158:
		return umagicOK64(auxIntToInt64(r.nums[2])) && umagic64(auxIntToInt64(r.nums[2])).m&1 == 0
	case 1159:
		return umagicOK64(auxIntToInt64(r.nums[2])) && auxIntToInt64(r.nums[2])&1 == 0
	case 1160:
		return umagicOK64(auxIntToInt64(r.nums[2]))
	case 1161:
		return isPowerOfTwo(auxIntToInt8(r.nums[2]))
	case 1162:
		return smagicOK8(auxIntToInt8(r.nums[2]))
	case 1163:
		return umagicOK8(auxIntToInt8(r.nums[2]))
	case 1164:
		return (r.values[4].Op != OpConst16 && r.values[2].Op != OpConst16)
	case 1165:
		return r.types[3] == (r.types[1])
	case 1166:
		return auxIntToInt64(r.nums[4]) < 16 && auxIntToInt64(r.nums[6]) == 16-auxIntToInt64(r.nums[4]) && canRotate(r.f.Config, 16)
	case 1167:
		return auxIntToInt64(r.nums[7]) == (16)
	case 1168:
		return (shiftIsBounded(r.values[1]) || shiftIsBounded(r.values[2])) && canRotate(r.f.Config, 16)
	case 1169:
		return auxIntToInt32(r.nums[7]) == (16)
	case 1170:
		return auxIntToInt16(r.nums[7]) == (16)
	case 1171:
		return auxIntToInt8(r.nums[7]) == (16)
	case 1172:
		return (shiftIsBounded(r.values[2]) || shiftIsBounded(r.values[1])) && canRotate(r.f.Config, 16)
	case 1173:
		return (r.values[4].Op != OpConst32 && r.values[2].Op != OpConst32)
	case 1174:
		return auxIntToInt64(r.nums[4]) < 32 && auxIntToInt64(r.nums[6]) == 32-auxIntToInt64(r.nums[4]) && canRotate(r.f.Config, 32)
	case 1175:
		return auxIntToInt64(r.nums[7]) == (32)
	case 1176:
		return (shiftIsBounded(r.values[1]) || shiftIsBounded(r.values[2])) && canRotate(r.f.Config, 32)
	case 1177:
		return auxIntToInt32(r.nums[7]) == (32)
	case 1178:
		return auxIntToInt16(r.nums[7]) == (32)
	case 1179:
		return auxIntToInt8(r.nums[7]) == (32)
	case 1180:
		return (shiftIsBounded(r.values[2]) || shiftIsBounded(r.values[1])) && canRotate(r.f.Config, 32)
	case 1181:
		return auxIntToFloat32(r.nums[1])+auxIntToFloat32(r.nums[2]) == auxIntToFloat32(r.nums[1])+auxIntToFloat32(r.nums[2])
	case 1182:
		return (r.values[4].Op != OpConst64 && r.values[2].Op != OpConst64)
	case 1183:
		return auxIntToInt64(r.nums[4]) < 64 && auxIntToInt64(r.nums[6]) == 64-auxIntToInt64(r.nums[4]) && canRotate(r.f.Config, 64)
	case 1184:
		return auxIntToInt64(r.nums[7]) == (64)
	case 1185:
		return (shiftIsBounded(r.values[1]) || shiftIsBounded(r.values[2])) && canRotate(r.f.Config, 64)
	case 1186:
		return auxIntToInt32(r.nums[7]) == (64)
	case 1187:
		return auxIntToInt16(r.nums[7]) == (64)
	case 1188:
		return auxIntToInt8(r.nums[7]) == (64)
	case 1189:
		return (shiftIsBounded(r.values[2]) || shiftIsBounded(r.values[1])) && canRotate(r.f.Config, 64)
	case 1190:
		return auxIntToFloat64(r.nums[1])+auxIntToFloat64(r.nums[2]) == auxIntToFloat64(r.nums[1])+auxIntToFloat64(r.nums[2])
	case 1191:
		return auxIntToInt64(r.nums[3]) >= 0 && auxIntToInt64(r.nums[3]) <= 1
	case 1192:
		return (r.values[4].Op != OpConst8 && r.values[2].Op != OpConst8)
	case 1193:
		return auxIntToInt64(r.nums[4]) < 8 && auxIntToInt64(r.nums[6]) == 8-auxIntToInt64(r.nums[4]) && canRotate(r.f.Config, 8)
	case 1194:
		return auxIntToInt64(r.nums[7]) == (8)
	case 1195:
		return (shiftIsBounded(r.values[1]) || shiftIsBounded(r.values[2])) && canRotate(r.f.Config, 8)
	case 1196:
		return auxIntToInt32(r.nums[7]) == (8)
	case 1197:
		return auxIntToInt16(r.nums[7]) == (8)
	case 1198:
		return auxIntToInt8(r.nums[7]) == (8)
	case 1199:
		return (shiftIsBounded(r.values[2]) || shiftIsBounded(r.values[1])) && canRotate(r.f.Config, 8)
	case 1200:
		return auxIntToInt64(r.nums[3]) >= int64(16-ntz16(auxIntToInt16(r.nums[1])))
	case 1201:
		return auxIntToInt64(r.nums[3]) >= int64(16-nlz16(auxIntToInt16(r.nums[1])))
	case 1202:
		return auxIntToInt64(r.nums[3]) >= int64(32-ntz32(auxIntToInt32(r.nums[1])))
	case 1203:
		return auxIntToInt64(r.nums[3]) >= int64(32-nlz32(auxIntToInt32(r.nums[1])))
	case 1204:
		return auxIntToInt64(r.nums[3]) >= int64(64-ntz64(auxIntToInt64(r.nums[1])))
	case 1205:
		return auxIntToInt64(r.nums[3]) >= int64(64-nlz64(auxIntToInt64(r.nums[1])))
	case 1206:
		return auxIntToInt64(r.nums[3]) >= int64(8-ntz8(auxIntToInt8(r.nums[1])))
	case 1207:
		return auxIntToInt64(r.nums[3]) >= int64(8-nlz8(auxIntToInt8(r.nums[1])))
	case 1208:
		return auxIntToInt64(r.nums[6]) >= auxIntToInt64(r.nums[3])
	case 1209:
		return auxIntToInt32(r.nums[6]) >= auxIntToInt32(r.nums[3])
	case 1210:
		return auxIntToInt16(r.nums[6]) >= auxIntToInt16(r.nums[3])
	case 1211:
		return auxIntToInt8(r.nums[6]) >= auxIntToInt8(r.nums[3])
	case 1212:
		return auxIntToInt64(r.nums[6]) >= auxIntToInt64(r.nums[3])+1 && auxIntToInt64(r.nums[3])+1 > auxIntToInt64(r.nums[3])
	case 1213:
		return auxIntToInt32(r.nums[6]) >= auxIntToInt32(r.nums[3])+1 && auxIntToInt32(r.nums[3])+1 > auxIntToInt32(r.nums[3])
	case 1214:
		return auxIntToInt16(r.nums[6]) >= auxIntToInt16(r.nums[3])+1 && auxIntToInt16(r.nums[3])+1 > auxIntToInt16(r.nums[3])
	case 1215:
		return auxIntToInt8(r.nums[6]) >= auxIntToInt8(r.nums[3])+1 && auxIntToInt8(r.nums[3])+1 > auxIntToInt8(r.nums[3])
	case 1216:
		return uint64(auxIntToInt64(r.nums[6])) >= uint64(auxIntToInt64(r.nums[3]))
	case 1217:
		return uint32(auxIntToInt32(r.nums[6])) >= uint32(auxIntToInt32(r.nums[3]))
	case 1218:
		return uint16(auxIntToInt16(r.nums[6])) >= uint16(auxIntToInt16(r.nums[3]))
	case 1219:
		return uint8(auxIntToInt8(r.nums[6])) >= uint8(auxIntToInt8(r.nums[3]))
	case 1220:
		return uint64(auxIntToInt64(r.nums[6])) >= uint64(auxIntToInt64(r.nums[3])+1) && uint64(auxIntToInt64(r.nums[3])+1) > uint64(auxIntToInt64(r.nums[3]))
	case 1221:
		return uint32(auxIntToInt32(r.nums[6])) >= uint32(auxIntToInt32(r.nums[3])+1) && uint32(auxIntToInt32(r.nums[3])+1) > uint32(auxIntToInt32(r.nums[3]))
	case 1222:
		return uint16(auxIntToInt16(r.nums[6])) >= uint16(auxIntToInt16(r.nums[3])+1) && uint16(auxIntToInt16(r.nums[3])+1) > uint16(auxIntToInt16(r.nums[3]))
	case 1223:
		return uint8(auxIntToInt8(r.nums[6])) >= uint8(auxIntToInt8(r.nums[3])+1) && uint8(auxIntToInt8(r.nums[3])+1) > uint8(auxIntToInt8(r.nums[3]))
	case 1224:
		return auxIntToInt64(r.nums[4])|auxIntToInt64(r.nums[6]) == auxIntToInt64(r.nums[4]) && oneBit(auxIntToInt64(r.nums[4])^auxIntToInt64(r.nums[6]))
	case 1225:
		return auxIntToInt32(r.nums[4])|auxIntToInt32(r.nums[6]) == auxIntToInt32(r.nums[4]) && oneBit(auxIntToInt32(r.nums[4])^auxIntToInt32(r.nums[6]))
	case 1226:
		return auxIntToInt16(r.nums[4])|auxIntToInt16(r.nums[6]) == auxIntToInt16(r.nums[4]) && oneBit(auxIntToInt16(r.nums[4])^auxIntToInt16(r.nums[6]))
	case 1227:
		return auxIntToInt8(r.nums[4])|auxIntToInt8(r.nums[6]) == auxIntToInt8(r.nums[4]) && oneBit(auxIntToInt8(r.nums[4])^auxIntToInt8(r.nums[6]))
	case 1228:
		return r.f.Config.PtrSize == 8
	case 1229:
		return r.f.Config.PtrSize == 4
	case 1230:
		return auxIntToInt16(r.nums[2]) == (-1)
	case 1231:
		return auxIntToInt8(r.nums[2]) == (-1)
	case 1232:
		return auxIntToBool(r.nums[2]) == (true)
	case 1233:
		return auxIntToBool(r.nums[2]) == (false)
	case 1234:
		return r.f.Config.arch != "arm64"
	case 1235:
		return auxIntToInt16(r.nums[3]) == (1)
	case 1236:
		return auxIntToInt8(r.nums[3]) == (-1)
	case 1237:
		return auxIntToInt32(r.nums[3]) == (-1)
	case 1238:
		return auxIntToInt16(r.nums[3]) == (-1)
	case 1239:
		return r.f.Config.PtrSize == 4 && auxToString(r.aux[0]) == ""
	case 1240:
		return r.f.Config.PtrSize == 8 && auxToString(r.aux[0]) == ""
	case 1241:
		return r.f.Config.PtrSize == 4 && auxToString(r.aux[0]) != ""
	case 1242:
		return r.f.Config.PtrSize == 8 && auxToString(r.aux[0]) != ""
	case 1243:
		return auxIntToFloat32(r.nums[1]) >= -1<<31 && auxIntToFloat32(r.nums[1]) < 1<<31
	case 1244:
		return auxIntToFloat32(r.nums[1]) >= -1<<63 && auxIntToFloat32(r.nums[1]) < 1<<63
	case 1245:
		return auxIntToFloat64(r.nums[1]) >= -1<<31 && auxIntToFloat64(r.nums[1]) < 1<<31
	case 1246:
		return auxIntToFloat64(r.nums[1]) >= -1<<63 && auxIntToFloat64(r.nums[1]) < 1<<63
	case 1247:
		return auxIntToBool(r.nums[1]) == (false)
	case 1248:
		return auxIntToBool(r.nums[1]) == (true)
	case 1249:
		return auxIntToInt16(r.nums[2]) != 0
	case 1250:
		return auxIntToInt16(r.nums[2]) < 0 && auxIntToInt16(r.nums[2]) != -1<<15
	case 1251:
		return auxIntToInt16(r.nums[2]) == (-1 << 15)
	case 1252:
		return isUnsignedPowerOfTwo(uint16(auxIntToInt16(r.nums[2])))
	case 1253:
		return auxIntToInt32(r.nums[2]) < 0 && auxIntToInt32(r.nums[2]) != -1<<31
	case 1254:
		return auxIntToInt32(r.nums[2]) == (-1 << 31)
	case 1255:
		return auxIntToFloat32(r.nums[1])/auxIntToFloat32(r.nums[2]) == auxIntToFloat32(r.nums[1])/auxIntToFloat32(r.nums[2])
	case 1256:
		return reciprocalExact32(auxIntToFloat32(r.nums[2]))
	case 1257:
		return auxIntToInt64(r.nums[2]) < 0 && auxIntToInt64(r.nums[2]) != -1<<63
	case 1258:
		return isNonNegative(r.values[1])
	case 1259:
		return auxIntToFloat64(r.nums[1])/auxIntToFloat64(r.nums[2]) == auxIntToFloat64(r.nums[1])/auxIntToFloat64(r.nums[2])
	case 1260:
		return reciprocalExact64(auxIntToFloat64(r.nums[2]))
	case 1261:
		return auxIntToInt8(r.nums[2]) != 0
	case 1262:
		return auxIntToInt8(r.nums[2]) < 0 && auxIntToInt8(r.nums[2]) != -1<<7
	case 1263:
		return auxIntToInt8(r.nums[2]) == (-1 << 7)
	case 1264:
		return isUnsignedPowerOfTwo(uint8(auxIntToInt8(r.nums[2])))
	case 1265:
		return auxIntToInt16(r.nums[2]) == (0)
	case 1266:
		return r.values[3].Op != OpConst16 && udivisibleOK16(auxIntToInt16(r.nums[4])) && !hasSmallRotate(r.f.Config)
	case 1267:
		return r.values[3].Op != OpConst16 && sdivisibleOK16(auxIntToInt16(r.nums[4])) && !hasSmallRotate(r.f.Config)
	case 1268:
		return r.types[4] == (r.types[1])
	case 1269:
		return r.types[2] == (r.types[1])
	case 1270:
		return auxIntToInt16(r.nums[2]) == (auxIntToInt16(r.nums[4]))
	case 1271:
		return oneBit(auxIntToInt16(r.nums[4]))
	case 1272:
		return auxIntToInt16(r.nums[2]) == (1)
	case 1273:
		return auxIntToInt32(r.nums[2]) == (auxIntToInt32(r.nums[4]))
	case 1274:
		return oneBit(auxIntToInt32(r.nums[4]))
	case 1275:
		return auxIntToInt64(r.nums[2]) == (auxIntToInt64(r.nums[4]))
	case 1276:
		return oneBit(auxIntToInt64(r.nums[4]))
	case 1277:
		return auxIntToInt8(r.nums[2]) == (0)
	case 1278:
		return r.values[3].Op != OpConst8 && udivisibleOK8(auxIntToInt8(r.nums[4])) && !hasSmallRotate(r.f.Config)
	case 1279:
		return r.values[3].Op != OpConst8 && sdivisibleOK8(auxIntToInt8(r.nums[4])) && !hasSmallRotate(r.f.Config)
	case 1280:
		return auxIntToInt8(r.nums[2]) == (auxIntToInt8(r.nums[4]))
	case 1281:
		return oneBit(auxIntToInt8(r.nums[4]))
	case 1282:
		return auxIntToInt8(r.nums[2]) == (1)
	case 1283:
		return isSamePtr(r.values[3], r.values[2])
	case 1284:
		return isSamePtr(r.values[3], r.values[4])
	case 1285:
		return (1 << 8) <= auxIntToInt32(r.nums[2])
	case 1286:
		return (1 << 8) <= auxIntToInt64(r.nums[2])
	case 1287:
		return (1 << 16) <= auxIntToInt32(r.nums[2])
	case 1288:
		return (1 << 16) <= auxIntToInt64(r.nums[2])
	case 1289:
		return 0 <= auxIntToInt8(r.nums[2]) && auxIntToInt8(r.nums[2]) < auxIntToInt8(r.nums[4])
	case 1290:
		return 0 <= auxIntToInt8(r.nums[3]) && int16(auxIntToInt8(r.nums[3])) < auxIntToInt16(r.nums[5])
	case 1291:
		return 0 <= auxIntToInt8(r.nums[3]) && int32(auxIntToInt8(r.nums[3])) < auxIntToInt32(r.nums[5])
	case 1292:
		return 0 <= auxIntToInt8(r.nums[3]) && int64(auxIntToInt8(r.nums[3])) < auxIntToInt64(r.nums[5])
	case 1293:
		return 0 <= auxIntToInt16(r.nums[2]) && auxIntToInt16(r.nums[2]) < auxIntToInt16(r.nums[4])
	case 1294:
		return 0 <= auxIntToInt16(r.nums[3]) && int32(auxIntToInt16(r.nums[3])) < auxIntToInt32(r.nums[5])
	case 1295:
		return 0 <= auxIntToInt16(r.nums[3]) && int64(auxIntToInt16(r.nums[3])) < auxIntToInt64(r.nums[5])
	case 1296:
		return 0 <= auxIntToInt32(r.nums[2]) && auxIntToInt32(r.nums[2]) < auxIntToInt32(r.nums[4])
	case 1297:
		return 0 <= auxIntToInt32(r.nums[3]) && int64(auxIntToInt32(r.nums[3])) < auxIntToInt64(r.nums[5])
	case 1298:
		return 0 <= auxIntToInt64(r.nums[2]) && auxIntToInt64(r.nums[2]) < auxIntToInt64(r.nums[4])
	case 1299:
		return 0 < auxIntToInt64(r.nums[3]) && auxIntToInt64(r.nums[3]) < 8 && 1<<uint(8-auxIntToInt64(r.nums[3]))-1 < auxIntToInt64(r.nums[4])
	case 1300:
		return 0 < auxIntToInt64(r.nums[3]) && auxIntToInt64(r.nums[3]) < 8 && 1<<uint(8-auxIntToInt64(r.nums[3]))-1 < auxIntToInt32(r.nums[4])
	case 1301:
		return 0 < auxIntToInt64(r.nums[3]) && auxIntToInt64(r.nums[3]) < 8 && 1<<uint(8-auxIntToInt64(r.nums[3]))-1 < auxIntToInt16(r.nums[4])
	case 1302:
		return 0 < auxIntToInt64(r.nums[2]) && auxIntToInt64(r.nums[2]) < 8 && 1<<uint(8-auxIntToInt64(r.nums[2]))-1 < auxIntToInt64(r.nums[3])
	case 1303:
		return 0 < auxIntToInt64(r.nums[3]) && auxIntToInt64(r.nums[3]) < 16 && 1<<uint(16-auxIntToInt64(r.nums[3]))-1 < auxIntToInt64(r.nums[4])
	case 1304:
		return 0 < auxIntToInt64(r.nums[2]) && auxIntToInt64(r.nums[2]) < 16 && 1<<uint(16-auxIntToInt64(r.nums[2]))-1 < auxIntToInt64(r.nums[3])
	case 1305:
		return 0 < auxIntToInt64(r.nums[3]) && auxIntToInt64(r.nums[3]) < 32 && 1<<uint(32-auxIntToInt64(r.nums[3]))-1 < auxIntToInt64(r.nums[4])
	case 1306:
		return 0 < auxIntToInt64(r.nums[2]) && auxIntToInt64(r.nums[2]) < 32 && 1<<uint(32-auxIntToInt64(r.nums[2]))-1 < auxIntToInt64(r.nums[3])
	case 1307:
		return 0 < auxIntToInt64(r.nums[2]) && auxIntToInt64(r.nums[2]) < 64 && 1<<uint(64-auxIntToInt64(r.nums[2]))-1 < auxIntToInt64(r.nums[3])
	case 1308:
		return 0 <= auxIntToInt32(r.nums[2]) && auxIntToInt32(r.nums[2]) <= auxIntToInt32(r.nums[4])
	case 1309:
		return 0 <= auxIntToInt64(r.nums[2]) && auxIntToInt64(r.nums[2]) <= auxIntToInt64(r.nums[4])
	case 1310:
		return auxIntToInt16(r.nums[1]) == (0)
	case 1311:
		return auxIntToInt16(r.nums[4]) >= 0
	case 1312:
		return auxIntToInt64(r.nums[3]) > 0
	case 1313:
		return auxIntToInt16(r.nums[1]) == (math.MinInt16)
	case 1314:
		return auxIntToInt16(r.nums[1]) == (math.MaxInt16)
	case 1315:
		return auxIntToInt16(r.nums[2]) == (math.MinInt16)
	case 1316:
		return auxIntToInt16(r.nums[1]) == (-1)
	case 1317:
		return auxIntToInt32(r.nums[4]) >= 0
	case 1318:
		return auxIntToInt32(r.nums[1]) == (math.MinInt32)
	case 1319:
		return auxIntToInt32(r.nums[1]) == (math.MaxInt32)
	case 1320:
		return auxIntToInt32(r.nums[2]) == (math.MinInt32)
	case 1321:
		return auxIntToInt64(r.nums[4]) >= 0
	case 1322:
		return auxIntToInt64(r.nums[1]) == (math.MinInt64)
	case 1323:
		return auxIntToInt64(r.nums[1]) == (math.MaxInt64)
	case 1324:
		return auxIntToInt64(r.nums[2]) == (math.MinInt64)
	case 1325:
		return auxIntToInt8(r.nums[4]) >= 0
	case 1326:
		return auxIntToInt8(r.nums[1]) == (math.MinInt8)
	case 1327:
		return auxIntToInt8(r.nums[1]) == (math.MaxInt8)
	case 1328:
		return auxIntToInt8(r.nums[2]) == (math.MinInt8)
	case 1329:
		return auxIntToInt8(r.nums[1]) == (-1)
	case 1330:
		return isNonNegative(r.values[2])
	case 1331:
		return auxIntToInt16(r.nums[2]) == (math.MinInt16 + 1)
	case 1332:
		return auxIntToInt16(r.nums[1]) == (math.MaxInt16 - 1)
	case 1333:
		return auxIntToInt16(r.nums[1]) == (-2)
	case 1334:
		return auxIntToInt32(r.nums[2]) == (math.MinInt32 + 1)
	case 1335:
		return auxIntToInt32(r.nums[1]) == (math.MaxInt32 - 1)
	case 1336:
		return auxIntToInt32(r.nums[1]) == (-2)
	case 1337:
		return auxIntToInt64(r.nums[2]) == (math.MinInt64 + 1)
	case 1338:
		return auxIntToInt64(r.nums[1]) == (math.MaxInt64 - 1)
	case 1339:
		return auxIntToInt64(r.nums[1]) == (-2)
	case 1340:
		return auxIntToInt8(r.nums[2]) == (math.MinInt8 + 1)
	case 1341:
		return auxIntToInt8(r.nums[1]) == (math.MaxInt8 - 1)
	case 1342:
		return auxIntToInt8(r.nums[1]) == (-2)
	case 1343:
		return isSamePtr(r.values[1], r.values[3]) && copyCompatibleType(r.types[0], r.values[4].Type) && r.types[0].Size() == auxToType(r.aux[2]).Size()
	case 1344:
		return isSamePtr(r.values[1], r.values[5]) && copyCompatibleType(r.types[0], r.values[6].Type) && r.types[0].Size() == auxToType(r.aux[4]).Size() && disjoint(r.values[5], auxToType(r.aux[4]).Size(), r.values[3], auxToType(r.aux[2]).Size())
	case 1345:
		return isSamePtr(r.values[1], r.values[7]) && copyCompatibleType(r.types[0], r.values[8].Type) && r.types[0].Size() == auxToType(r.aux[6]).Size() && disjoint(r.values[7], auxToType(r.aux[6]).Size(), r.values[3], auxToType(r.aux[2]).Size()) && disjoint(r.values[7], auxToType(r.aux[6]).Size(), r.values[5], auxToType(r.aux[4]).Size())
	case 1346:
		return isSamePtr(r.values[1], r.values[9]) && copyCompatibleType(r.types[0], r.values[10].Type) && r.types[0].Size() == auxToType(r.aux[8]).Size() && disjoint(r.values[9], auxToType(r.aux[8]).Size(), r.values[3], auxToType(r.aux[2]).Size()) && disjoint(r.values[9], auxToType(r.aux[8]).Size(), r.values[5], auxToType(r.aux[4]).Size()) && disjoint(r.values[9], auxToType(r.aux[8]).Size(), r.values[7], auxToType(r.aux[6]).Size())
	case 1347:
		return isSamePtr(r.values[1], r.values[3]) && auxToType(r.aux[2]).Size() == 8 && is64BitFloat(r.types[0]) && !math.IsNaN(math.Float64frombits(uint64(auxIntToInt64(r.nums[4]))))
	case 1348:
		return isSamePtr(r.values[1], r.values[3]) && auxToType(r.aux[2]).Size() == 4 && is32BitFloat(r.types[0]) && !math.IsNaN(float64(math.Float32frombits(uint32(auxIntToInt32(r.nums[4])))))
	case 1349:
		return isSamePtr(r.values[1], r.values[3]) && auxToType(r.aux[2]).Size() == 8 && is64BitInt(r.types[0])
	case 1350:
		return isSamePtr(r.values[1], r.values[3]) && auxToType(r.aux[2]).Size() == 4 && is32BitInt(r.types[0])
	case 1351:
		return auxIntToInt64(r.nums[1]) >= 0 && auxIntToInt64(r.nums[1])+r.types[0].Size() <= auxIntToInt64(r.nums[5]) && isSamePtr(r.values[2], r.values[6]) && CanSSA(r.types[0]) && disjoint(r.values[1], r.types[0].Size(), r.values[4], auxToType(r.aux[3]).Size())
	case 1352:
		return auxIntToInt64(r.nums[1]) >= 0 && auxIntToInt64(r.nums[1])+r.types[0].Size() <= auxIntToInt64(r.nums[7]) && isSamePtr(r.values[2], r.values[8]) && CanSSA(r.types[0]) && disjoint(r.values[1], r.types[0].Size(), r.values[4], auxToType(r.aux[3]).Size()) && disjoint(r.values[1], r.types[0].Size(), r.values[6], auxToType(r.aux[5]).Size())
	case 1353:
		return auxIntToInt64(r.nums[1]) >= 0 && auxIntToInt64(r.nums[1])+r.types[0].Size() <= auxIntToInt64(r.nums[9]) && isSamePtr(r.values[2], r.values[10]) && CanSSA(r.types[0]) && disjoint(r.values[1], r.types[0].Size(), r.values[4], auxToType(r.aux[3]).Size()) && disjoint(r.values[1], r.types[0].Size(), r.values[6], auxToType(r.aux[5]).Size()) && disjoint(r.values[1], r.types[0].Size(), r.values[8], auxToType(r.aux[7]).Size())
	case 1354:
		return auxIntToInt64(r.nums[1]) >= 0 && auxIntToInt64(r.nums[1])+r.types[0].Size() <= auxIntToInt64(r.nums[11]) && isSamePtr(r.values[2], r.values[12]) && CanSSA(r.types[0]) && disjoint(r.values[1], r.types[0].Size(), r.values[4], auxToType(r.aux[3]).Size()) && disjoint(r.values[1], r.types[0].Size(), r.values[6], auxToType(r.aux[5]).Size()) && disjoint(r.values[1], r.types[0].Size(), r.values[8], auxToType(r.aux[7]).Size()) && disjoint(r.values[1], r.types[0].Size(), r.values[10], auxToType(r.aux[9]).Size())
	case 1355:
		return r.types[0].IsBoolean() && isSamePtr(r.values[2], r.values[4]) && auxIntToInt64(r.nums[3]) >= auxIntToInt64(r.nums[1])+1
	case 1356:
		return is8BitInt(r.types[0]) && isSamePtr(r.values[2], r.values[4]) && auxIntToInt64(r.nums[3]) >= auxIntToInt64(r.nums[1])+1
	case 1357:
		return is16BitInt(r.types[0]) && isSamePtr(r.values[2], r.values[4]) && auxIntToInt64(r.nums[3]) >= auxIntToInt64(r.nums[1])+2
	case 1358:
		return is32BitInt(r.types[0]) && isSamePtr(r.values[2], r.values[4]) && auxIntToInt64(r.nums[3]) >= auxIntToInt64(r.nums[1])+4
	case 1359:
		return is64BitInt(r.types[0]) && isSamePtr(r.values[2], r.values[4]) && auxIntToInt64(r.nums[3]) >= auxIntToInt64(r.nums[1])+8
	case 1360:
		return is32BitFloat(r.types[0]) && isSamePtr(r.values[2], r.values[4]) && auxIntToInt64(r.nums[3]) >= auxIntToInt64(r.nums[1])+4
	case 1361:
		return is64BitFloat(r.types[0]) && isSamePtr(r.values[2], r.values[4]) && auxIntToInt64(r.nums[3]) >= auxIntToInt64(r.nums[1])+8
	case 1362:
		return r.types[0].IsStruct() && r.types[0].Size() > 0 && CanSSA(r.types[0]) && !r.types[0].IsSIMD()
	case 1363:
		return r.types[0].IsArray() && r.types[0].NumElem() == 1 && CanSSA(r.types[0])
	case 1364:
		return r.types[0].Size() == 0
	case 1365:
		return r.types[0] == ((&r.f.Config.Types).Int8)
	case 1366:
		return symIsRO(auxToSym(r.aux[1]))
	case 1367:
		return r.types[0] == ((&r.f.Config.Types).Int16)
	case 1368:
		return r.types[0] == ((&r.f.Config.Types).Int32)
	case 1369:
		return r.types[0] == ((&r.f.Config.Types).Int64)
	case 1370:
		return isFixedLoad(r.values[0], auxToSym(r.aux[1]), 0)
	case 1371:
		return isFixedLoad(r.values[0], auxToSym(r.aux[2]), 0)
	case 1372:
		return isFixedLoad(r.values[0], auxToSym(r.aux[3]), 0)
	case 1373:
		return isFixedLoad(r.values[0], auxToSym(r.aux[4]), 0)
	case 1374:
		return isFixedLoad(r.values[0], auxToSym(r.aux[2]), auxIntToInt64(r.nums[1]))
	case 1375:
		return isFixedLoad(r.values[0], auxToSym(r.aux[3]), auxIntToInt64(r.nums[1]))
	case 1376:
		return isFixedLoad(r.values[0], auxToSym(r.aux[4]), auxIntToInt64(r.nums[1]))
	case 1377:
		return isFixedLoad(r.values[0], auxToSym(r.aux[5]), auxIntToInt64(r.nums[1]))
	case 1378:
		return 0 < auxIntToInt16(r.nums[2]) && auxIntToInt16(r.nums[2]) < 16
	case 1379:
		return 0 < auxIntToInt32(r.nums[2]) && auxIntToInt32(r.nums[2]) < 16
	case 1380:
		return !uaddOvf(auxIntToInt64(r.nums[3]), auxIntToInt64(r.nums[4]))
	case 1381:
		return auxIntToInt64(r.nums[4]) == (auxIntToInt64(r.nums[3]))
	case 1382:
		return auxIntToInt64(r.nums[3]) >= 0 && auxIntToInt64(r.nums[3]) < 16 && r.values[1].Uses == 1
	case 1383:
		return uint64(auxIntToInt64(r.nums[4])) >= uint64(auxIntToInt64(r.nums[5])) && uint64(auxIntToInt64(r.nums[6])) >= uint64(auxIntToInt64(r.nums[5])) && !uaddOvf(auxIntToInt64(r.nums[4])-auxIntToInt64(r.nums[5]), auxIntToInt64(r.nums[6]))
	case 1384:
		return auxIntToInt64(r.nums[5]) >= auxIntToInt64(r.nums[6])
	case 1385:
		return auxIntToInt64(r.nums[5]) < auxIntToInt64(r.nums[6])
	case 1386:
		return 0 < auxIntToInt64(r.nums[2]) && auxIntToInt64(r.nums[2]) < 16
	case 1387:
		return 0 < auxIntToInt8(r.nums[2]) && auxIntToInt8(r.nums[2]) < 16
	case 1388:
		return 0 < auxIntToInt16(r.nums[2]) && auxIntToInt16(r.nums[2]) < 32
	case 1389:
		return 0 < auxIntToInt32(r.nums[2]) && auxIntToInt32(r.nums[2]) < 32
	case 1390:
		return auxIntToInt64(r.nums[3]) >= 0 && auxIntToInt64(r.nums[3]) < 32 && r.values[1].Uses == 1
	case 1391:
		return 0 < auxIntToInt64(r.nums[2]) && auxIntToInt64(r.nums[2]) < 32
	case 1392:
		return 0 < auxIntToInt8(r.nums[2]) && auxIntToInt8(r.nums[2]) < 32
	case 1393:
		return 0 < auxIntToInt16(r.nums[2]) && auxIntToInt16(r.nums[2]) < 64
	case 1394:
		return 0 < auxIntToInt32(r.nums[2]) && auxIntToInt32(r.nums[2]) < 64
	case 1395:
		return auxIntToInt64(r.nums[3]) >= 0 && auxIntToInt64(r.nums[3]) < 64 && r.values[1].Uses == 1
	case 1396:
		return 0 < auxIntToInt64(r.nums[2]) && auxIntToInt64(r.nums[2]) < 64
	case 1397:
		return 0 < auxIntToInt8(r.nums[2]) && auxIntToInt8(r.nums[2]) < 64
	case 1398:
		return 0 < auxIntToInt16(r.nums[2]) && auxIntToInt16(r.nums[2]) < 8
	case 1399:
		return 0 < auxIntToInt32(r.nums[2]) && auxIntToInt32(r.nums[2]) < 8
	case 1400:
		return auxIntToInt64(r.nums[3]) >= 0 && auxIntToInt64(r.nums[3]) < 8 && r.values[1].Uses == 1
	case 1401:
		return 0 < auxIntToInt64(r.nums[2]) && auxIntToInt64(r.nums[2]) < 8
	case 1402:
		return 0 < auxIntToInt8(r.nums[2]) && auxIntToInt8(r.nums[2]) < 8
	case 1403:
		return auxIntToInt64(r.nums[3]) == (2)
	case 1404:
		return canLoadUnaligned(r.f.Config)
	case 1405:
		return auxIntToInt64(r.nums[3]) == (4)
	case 1406:
		return auxIntToInt64(r.nums[3]) == (8)
	case 1407:
		return canLoadUnaligned(r.f.Config) && r.f.Config.PtrSize == 8
	case 1408:
		return isSamePtr(r.values[1], r.values[2])
	case 1409:
		return isNonNegative(r.values[1]) && isPowerOfTwo(auxIntToInt16(r.nums[2]))
	case 1410:
		return r.values[1].Op != OpConst16 && (auxIntToInt16(r.nums[2]) > 0 || auxIntToInt16(r.nums[2]) == -1<<15)
	case 1411:
		return r.values[1].Op != OpConst16 && auxIntToInt16(r.nums[2]) != 0
	case 1412:
		return isNonNegative(r.values[1]) && isPowerOfTwo(auxIntToInt32(r.nums[2]))
	case 1413:
		return r.values[1].Op != OpConst32 && (auxIntToInt32(r.nums[2]) > 0 || auxIntToInt32(r.nums[2]) == -1<<31)
	case 1414:
		return r.values[1].Op != OpConst32 && auxIntToInt32(r.nums[2]) != 0
	case 1415:
		return isNonNegative(r.values[1]) && isPowerOfTwo(auxIntToInt64(r.nums[2]))
	case 1416:
		return r.values[1].Op != OpConst64 && (auxIntToInt64(r.nums[2]) > 0 || auxIntToInt64(r.nums[2]) == -1<<63)
	case 1417:
		return r.values[1].Op != OpConst64 && auxIntToInt64(r.nums[2]) != 0
	case 1418:
		return isNonNegative(r.values[1]) && isPowerOfTwo(auxIntToInt8(r.nums[2]))
	case 1419:
		return r.values[1].Op != OpConst8 && (auxIntToInt8(r.nums[2]) > 0 || auxIntToInt8(r.nums[2]) == -1<<7)
	case 1420:
		return r.values[1].Op != OpConst8 && auxIntToInt8(r.nums[2]) != 0
	case 1421:
		return auxToType(r.aux[3]) == (auxToType(r.aux[0]))
	case 1422:
		return auxIntToInt64(r.nums[4]) == (auxIntToInt64(r.nums[0]))
	case 1423:
		return auxToType(r.aux[4]) == (auxToType(r.aux[0]))
	case 1424:
		return isSamePtr(r.values[2], r.values[5])
	case 1425:
		return symIsROZero(auxToSym(r.aux[2]))
	case 1426:
		return isSamePtr(r.values[1], r.values[5]) && r.values[3].Uses == 1 && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[4])+auxToType(r.aux[3]).Size() && disjoint(r.values[2], auxIntToInt64(r.nums[0]), r.values[4], auxToType(r.aux[3]).Size()) && clobber(r.values[3])
	case 1427:
		return r.values[3].Uses == 1 && isSamePtr(r.values[1], r.values[4]) && disjoint(r.values[2], auxIntToInt64(r.nums[0]), r.values[4], auxIntToInt64(r.nums[0])) && clobber(r.values[3])
	case 1428:
		return r.values[4].Uses == 1 && r.values[3].Uses == 1 && isSamePtr(r.values[1], r.values[5]) && disjoint(r.values[2], auxIntToInt64(r.nums[0]), r.values[5], auxIntToInt64(r.nums[0])) && clobber(r.values[4], r.values[3])
	case 1429:
		return isSamePtr(r.values[2], r.values[5]) && isSamePtr(r.values[5], r.values[9]) && auxToType(r.aux[3]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[7]).Alignment() <= auxToType(r.aux[0]).Alignment() && registerizable(r.block, auxToType(r.aux[3])) && registerizable(r.block, auxToType(r.aux[7])) && auxIntToInt64(r.nums[4]) == auxToType(r.aux[7]).Size() && auxIntToInt64(r.nums[0]) == auxToType(r.aux[3]).Size()+auxToType(r.aux[7]).Size()
	case 1430:
		return auxIntToInt64(r.nums[12]) == (0)
	case 1431:
		return isSamePtr(r.values[2], r.values[5]) && isSamePtr(r.values[5], r.values[9]) && isSamePtr(r.values[9], r.values[13]) && auxToType(r.aux[3]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[7]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[11]).Alignment() <= auxToType(r.aux[0]).Alignment() && registerizable(r.block, auxToType(r.aux[3])) && registerizable(r.block, auxToType(r.aux[7])) && registerizable(r.block, auxToType(r.aux[11])) && auxIntToInt64(r.nums[8]) == auxToType(r.aux[11]).Size() && auxIntToInt64(r.nums[4])-auxIntToInt64(r.nums[8]) == auxToType(r.aux[7]).Size() && auxIntToInt64(r.nums[0]) == auxToType(r.aux[3]).Size()+auxToType(r.aux[7]).Size()+auxToType(r.aux[11]).Size()
	case 1432:
		return auxIntToInt64(r.nums[16]) == (0)
	case 1433:
		return isSamePtr(r.values[2], r.values[5]) && isSamePtr(r.values[5], r.values[9]) && isSamePtr(r.values[9], r.values[13]) && isSamePtr(r.values[13], r.values[17]) && auxToType(r.aux[3]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[7]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[11]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[15]).Alignment() <= auxToType(r.aux[0]).Alignment() && registerizable(r.block, auxToType(r.aux[3])) && registerizable(r.block, auxToType(r.aux[7])) && registerizable(r.block, auxToType(r.aux[11])) && registerizable(r.block, auxToType(r.aux[15])) && auxIntToInt64(r.nums[12]) == auxToType(r.aux[15]).Size() && auxIntToInt64(r.nums[8])-auxIntToInt64(r.nums[12]) == auxToType(r.aux[11]).Size() && auxIntToInt64(r.nums[4])-auxIntToInt64(r.nums[8]) == auxToType(r.aux[7]).Size() && auxIntToInt64(r.nums[0]) == auxToType(r.aux[3]).Size()+auxToType(r.aux[7]).Size()+auxToType(r.aux[11]).Size()+auxToType(r.aux[15]).Size()
	case 1434:
		return isSamePtr(r.values[2], r.values[6]) && isSamePtr(r.values[6], r.values[10]) && auxToType(r.aux[4]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[8]).Alignment() <= auxToType(r.aux[0]).Alignment() && registerizable(r.block, auxToType(r.aux[4])) && registerizable(r.block, auxToType(r.aux[8])) && auxIntToInt64(r.nums[5]) == auxToType(r.aux[8]).Size() && auxIntToInt64(r.nums[0]) == auxToType(r.aux[4]).Size()+auxToType(r.aux[8]).Size()
	case 1435:
		return auxIntToInt64(r.nums[13]) == (0)
	case 1436:
		return isSamePtr(r.values[2], r.values[6]) && isSamePtr(r.values[6], r.values[10]) && isSamePtr(r.values[10], r.values[14]) && auxToType(r.aux[4]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[8]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[12]).Alignment() <= auxToType(r.aux[0]).Alignment() && registerizable(r.block, auxToType(r.aux[4])) && registerizable(r.block, auxToType(r.aux[8])) && registerizable(r.block, auxToType(r.aux[12])) && auxIntToInt64(r.nums[9]) == auxToType(r.aux[12]).Size() && auxIntToInt64(r.nums[5])-auxIntToInt64(r.nums[9]) == auxToType(r.aux[8]).Size() && auxIntToInt64(r.nums[0]) == auxToType(r.aux[4]).Size()+auxToType(r.aux[8]).Size()+auxToType(r.aux[12]).Size()
	case 1437:
		return auxIntToInt64(r.nums[17]) == (0)
	case 1438:
		return isSamePtr(r.values[2], r.values[6]) && isSamePtr(r.values[6], r.values[10]) && isSamePtr(r.values[10], r.values[14]) && isSamePtr(r.values[14], r.values[18]) && auxToType(r.aux[4]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[8]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[12]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[16]).Alignment() <= auxToType(r.aux[0]).Alignment() && registerizable(r.block, auxToType(r.aux[4])) && registerizable(r.block, auxToType(r.aux[8])) && registerizable(r.block, auxToType(r.aux[12])) && registerizable(r.block, auxToType(r.aux[16])) && auxIntToInt64(r.nums[13]) == auxToType(r.aux[16]).Size() && auxIntToInt64(r.nums[9])-auxIntToInt64(r.nums[13]) == auxToType(r.aux[12]).Size() && auxIntToInt64(r.nums[5])-auxIntToInt64(r.nums[9]) == auxToType(r.aux[8]).Size() && auxIntToInt64(r.nums[0]) == auxToType(r.aux[4]).Size()+auxToType(r.aux[8]).Size()+auxToType(r.aux[12]).Size()+auxToType(r.aux[16]).Size()
	case 1439:
		return auxIntToInt64(r.nums[7]) == (auxIntToInt64(r.nums[0]))
	case 1440:
		return isSamePtr(r.values[2], r.values[5]) && isSamePtr(r.values[5], r.values[8]) && auxToType(r.aux[3]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[7]).Alignment() <= auxToType(r.aux[0]).Alignment() && registerizable(r.block, auxToType(r.aux[3])) && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[4])+auxToType(r.aux[3]).Size()
	case 1441:
		return auxIntToInt64(r.nums[11]) == (auxIntToInt64(r.nums[0]))
	case 1442:
		return isSamePtr(r.values[2], r.values[5]) && isSamePtr(r.values[5], r.values[9]) && isSamePtr(r.values[9], r.values[12]) && auxToType(r.aux[3]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[7]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[11]).Alignment() <= auxToType(r.aux[0]).Alignment() && registerizable(r.block, auxToType(r.aux[3])) && registerizable(r.block, auxToType(r.aux[7])) && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[4])+auxToType(r.aux[3]).Size() && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[8])+auxToType(r.aux[7]).Size()
	case 1443:
		return auxIntToInt64(r.nums[15]) == (auxIntToInt64(r.nums[0]))
	case 1444:
		return isSamePtr(r.values[2], r.values[5]) && isSamePtr(r.values[5], r.values[9]) && isSamePtr(r.values[9], r.values[13]) && isSamePtr(r.values[13], r.values[16]) && auxToType(r.aux[3]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[7]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[11]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[15]).Alignment() <= auxToType(r.aux[0]).Alignment() && registerizable(r.block, auxToType(r.aux[3])) && registerizable(r.block, auxToType(r.aux[7])) && registerizable(r.block, auxToType(r.aux[11])) && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[4])+auxToType(r.aux[3]).Size() && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[8])+auxToType(r.aux[7]).Size() && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[12])+auxToType(r.aux[11]).Size()
	case 1445:
		return auxIntToInt64(r.nums[19]) == (auxIntToInt64(r.nums[0]))
	case 1446:
		return isSamePtr(r.values[2], r.values[5]) && isSamePtr(r.values[5], r.values[9]) && isSamePtr(r.values[9], r.values[13]) && isSamePtr(r.values[13], r.values[17]) && isSamePtr(r.values[17], r.values[20]) && auxToType(r.aux[3]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[7]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[11]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[15]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[19]).Alignment() <= auxToType(r.aux[0]).Alignment() && registerizable(r.block, auxToType(r.aux[3])) && registerizable(r.block, auxToType(r.aux[7])) && registerizable(r.block, auxToType(r.aux[11])) && registerizable(r.block, auxToType(r.aux[15])) && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[4])+auxToType(r.aux[3]).Size() && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[8])+auxToType(r.aux[7]).Size() && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[12])+auxToType(r.aux[11]).Size() && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[16])+auxToType(r.aux[15]).Size()
	case 1447:
		return auxIntToInt64(r.nums[8]) == (auxIntToInt64(r.nums[0]))
	case 1448:
		return isSamePtr(r.values[2], r.values[6]) && isSamePtr(r.values[6], r.values[9]) && auxToType(r.aux[4]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[8]).Alignment() <= auxToType(r.aux[0]).Alignment() && registerizable(r.block, auxToType(r.aux[4])) && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[5])+auxToType(r.aux[4]).Size()
	case 1449:
		return auxIntToInt64(r.nums[12]) == (auxIntToInt64(r.nums[0]))
	case 1450:
		return isSamePtr(r.values[2], r.values[6]) && isSamePtr(r.values[6], r.values[10]) && isSamePtr(r.values[10], r.values[13]) && auxToType(r.aux[4]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[8]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[12]).Alignment() <= auxToType(r.aux[0]).Alignment() && registerizable(r.block, auxToType(r.aux[4])) && registerizable(r.block, auxToType(r.aux[8])) && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[5])+auxToType(r.aux[4]).Size() && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[9])+auxToType(r.aux[8]).Size()
	case 1451:
		return auxIntToInt64(r.nums[16]) == (auxIntToInt64(r.nums[0]))
	case 1452:
		return isSamePtr(r.values[2], r.values[6]) && isSamePtr(r.values[6], r.values[10]) && isSamePtr(r.values[10], r.values[14]) && isSamePtr(r.values[14], r.values[17]) && auxToType(r.aux[4]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[8]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[12]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[16]).Alignment() <= auxToType(r.aux[0]).Alignment() && registerizable(r.block, auxToType(r.aux[4])) && registerizable(r.block, auxToType(r.aux[8])) && registerizable(r.block, auxToType(r.aux[12])) && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[5])+auxToType(r.aux[4]).Size() && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[9])+auxToType(r.aux[8]).Size() && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[13])+auxToType(r.aux[12]).Size()
	case 1453:
		return auxIntToInt64(r.nums[20]) == (auxIntToInt64(r.nums[0]))
	case 1454:
		return isSamePtr(r.values[2], r.values[6]) && isSamePtr(r.values[6], r.values[10]) && isSamePtr(r.values[10], r.values[14]) && isSamePtr(r.values[14], r.values[18]) && isSamePtr(r.values[18], r.values[21]) && auxToType(r.aux[4]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[8]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[12]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[16]).Alignment() <= auxToType(r.aux[0]).Alignment() && auxToType(r.aux[20]).Alignment() <= auxToType(r.aux[0]).Alignment() && registerizable(r.block, auxToType(r.aux[4])) && registerizable(r.block, auxToType(r.aux[8])) && registerizable(r.block, auxToType(r.aux[12])) && registerizable(r.block, auxToType(r.aux[16])) && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[5])+auxToType(r.aux[4]).Size() && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[9])+auxToType(r.aux[8]).Size() && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[13])+auxToType(r.aux[12]).Size() && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[17])+auxToType(r.aux[16]).Size()
	case 1455:
		return auxToType(r.aux[0]).Compare(auxToType(r.aux[3])) == types.CMPeq && isSamePtr(r.values[2], r.values[4]) && isStackPtr(r.values[5]) && !isVolatile(r.values[5]) && disjoint(r.values[5], auxIntToInt64(r.nums[0]), r.values[4], auxIntToInt64(r.nums[0])) && (disjoint(r.values[5], auxIntToInt64(r.nums[0]), r.values[1], auxIntToInt64(r.nums[0])) || isInlinableMemmove(r.values[1], r.values[5], auxIntToInt64(r.nums[0]), r.f.Config))
	case 1456:
		return auxToType(r.aux[0]).Compare(auxToType(r.aux[4])) == types.CMPeq && isSamePtr(r.values[2], r.values[5]) && isStackPtr(r.values[6]) && !isVolatile(r.values[6]) && disjoint(r.values[6], auxIntToInt64(r.nums[0]), r.values[5], auxIntToInt64(r.nums[0])) && (disjoint(r.values[6], auxIntToInt64(r.nums[0]), r.values[1], auxIntToInt64(r.nums[0])) || isInlinableMemmove(r.values[1], r.values[6], auxIntToInt64(r.nums[0]), r.f.Config))
	case 1457:
		return !isPowerOfTwo(auxIntToInt16(r.nums[1]))
	case 1458:
		return isPowerOfTwo(auxIntToInt16(r.nums[2])) && r.values[0].Block.Func.pass.name != "opt"
	case 1459:
		return r.types[0].IsSigned() && isPowerOfTwo(-auxIntToInt16(r.nums[2])) && r.values[0].Block.Func.pass.name != "opt"
	case 1460:
		return !isPowerOfTwo(auxIntToInt32(r.nums[1]))
	case 1461:
		return isPowerOfTwo(auxIntToInt32(r.nums[2])) && r.values[0].Block.Func.pass.name != "opt"
	case 1462:
		return r.types[0].IsSigned() && isPowerOfTwo(-auxIntToInt32(r.nums[2])) && r.values[0].Block.Func.pass.name != "opt"
	case 1463:
		return auxIntToFloat32(r.nums[1])*auxIntToFloat32(r.nums[2]) == auxIntToFloat32(r.nums[1])*auxIntToFloat32(r.nums[2])
	case 1464:
		return auxIntToFloat32(r.nums[2]) == (1)
	case 1465:
		return auxIntToFloat32(r.nums[2]) == (-1)
	case 1466:
		return auxIntToFloat32(r.nums[2]) == (2)
	case 1467:
		return !isPowerOfTwo(auxIntToInt64(r.nums[1]))
	case 1468:
		return isPowerOfTwo(auxIntToInt64(r.nums[2])) && r.values[0].Block.Func.pass.name != "opt"
	case 1469:
		return r.types[0].IsSigned() && isPowerOfTwo(-auxIntToInt64(r.nums[2])) && r.values[0].Block.Func.pass.name != "opt"
	case 1470:
		return auxIntToFloat64(r.nums[1])*auxIntToFloat64(r.nums[2]) == auxIntToFloat64(r.nums[1])*auxIntToFloat64(r.nums[2])
	case 1471:
		return auxIntToFloat64(r.nums[2]) == (1)
	case 1472:
		return auxIntToFloat64(r.nums[2]) == (-1)
	case 1473:
		return auxIntToFloat64(r.nums[2]) == (2)
	case 1474:
		return !isPowerOfTwo(auxIntToInt8(r.nums[1]))
	case 1475:
		return isPowerOfTwo(auxIntToInt8(r.nums[2])) && r.values[0].Block.Func.pass.name != "opt"
	case 1476:
		return r.types[0].IsSigned() && isPowerOfTwo(-auxIntToInt8(r.nums[2])) && r.values[0].Block.Func.pass.name != "opt"
	case 1477:
		return auxIntToFloat32(r.nums[1]) != 0
	case 1478:
		return auxIntToFloat64(r.nums[1]) != 0
	case 1479:
		return isMalloc(r.values[2].Aux) && warnRule(r.f.fe.Debug_checknil(), r.values[0], "removed nil check")
	case 1480:
		return isMalloc(r.values[3].Aux) && warnRule(r.f.fe.Debug_checknil(), r.values[0], "removed nil check")
	case 1481:
		return warnRule(r.f.fe.Debug_checknil(), r.values[0], "removed nil check")
	case 1482:
		return isDictArgSym(auxToSym(r.aux[1]))
	case 1483:
		return r.values[0].Type.Compare(r.values[1].Type) == types.CMPeq
	case 1484:
		return ^(auxIntToInt16(r.nums[2]) | auxIntToInt16(r.nums[4])) == 0
	case 1485:
		return ^(auxIntToInt32(r.nums[2]) | auxIntToInt32(r.nums[4])) == 0
	case 1486:
		return ^(auxIntToInt64(r.nums[2]) | auxIntToInt64(r.nums[4])) == 0
	case 1487:
		return ^(auxIntToInt8(r.nums[2]) | auxIntToInt8(r.nums[4])) == 0
	case 1488:
		return auxIntToInt64(r.nums[3]) >= auxIntToInt64(r.nums[6])
	case 1489:
		return auxIntToInt32(r.nums[3]) >= auxIntToInt32(r.nums[6])
	case 1490:
		return auxIntToInt16(r.nums[3]) >= auxIntToInt16(r.nums[6])
	case 1491:
		return auxIntToInt8(r.nums[3]) >= auxIntToInt8(r.nums[6])
	case 1492:
		return auxIntToInt64(r.nums[3]) >= auxIntToInt64(r.nums[6])+1 && auxIntToInt64(r.nums[6])+1 > auxIntToInt64(r.nums[6])
	case 1493:
		return auxIntToInt32(r.nums[3]) >= auxIntToInt32(r.nums[6])+1 && auxIntToInt32(r.nums[6])+1 > auxIntToInt32(r.nums[6])
	case 1494:
		return auxIntToInt16(r.nums[3]) >= auxIntToInt16(r.nums[6])+1 && auxIntToInt16(r.nums[6])+1 > auxIntToInt16(r.nums[6])
	case 1495:
		return auxIntToInt8(r.nums[3]) >= auxIntToInt8(r.nums[6])+1 && auxIntToInt8(r.nums[6])+1 > auxIntToInt8(r.nums[6])
	case 1496:
		return uint64(auxIntToInt64(r.nums[3])) >= uint64(auxIntToInt64(r.nums[6]))
	case 1497:
		return uint32(auxIntToInt32(r.nums[3])) >= uint32(auxIntToInt32(r.nums[6]))
	case 1498:
		return uint16(auxIntToInt16(r.nums[3])) >= uint16(auxIntToInt16(r.nums[6]))
	case 1499:
		return uint8(auxIntToInt8(r.nums[3])) >= uint8(auxIntToInt8(r.nums[6]))
	case 1500:
		return uint64(auxIntToInt64(r.nums[3])) >= uint64(auxIntToInt64(r.nums[6])+1) && uint64(auxIntToInt64(r.nums[6])+1) > uint64(auxIntToInt64(r.nums[6]))
	case 1501:
		return uint32(auxIntToInt32(r.nums[3])) >= uint32(auxIntToInt32(r.nums[6])+1) && uint32(auxIntToInt32(r.nums[6])+1) > uint32(auxIntToInt32(r.nums[6]))
	case 1502:
		return uint16(auxIntToInt16(r.nums[3])) >= uint16(auxIntToInt16(r.nums[6])+1) && uint16(auxIntToInt16(r.nums[6])+1) > uint16(auxIntToInt16(r.nums[6]))
	case 1503:
		return uint8(auxIntToInt8(r.nums[3])) >= uint8(auxIntToInt8(r.nums[6])+1) && uint8(auxIntToInt8(r.nums[6])+1) > uint8(auxIntToInt8(r.nums[6]))
	case 1504:
		return auxIntToInt8(r.nums[2]) == (auxIntToInt8(r.nums[1]))
	case 1505:
		return auxIntToInt16(r.nums[2]) == (auxIntToInt16(r.nums[1]))
	case 1506:
		return auxIntToInt32(r.nums[2]) == (auxIntToInt32(r.nums[1]))
	case 1507:
		return auxIntToInt64(r.nums[2]) == (auxIntToInt64(r.nums[1]))
	case 1508:
		return r.values[1].Uses == 1 && r.values[3].Uses == 1
	case 1509:
		return r.f.Config.PtrSize == 4 && is32Bit(r.types[0].Elem().Size())
	case 1510:
		return auxIntToInt16(r.nums[2])%16 == 0
	case 1511:
		return auxIntToInt64(r.nums[4])&15 == 15
	case 1512:
		return auxIntToInt32(r.nums[4])&15 == 15
	case 1513:
		return auxIntToInt16(r.nums[4])&15 == 15
	case 1514:
		return auxIntToInt8(r.nums[4])&15 == 15
	case 1515:
		return auxIntToInt64(r.nums[5])&15 == 15
	case 1516:
		return auxIntToInt32(r.nums[5])&15 == 15
	case 1517:
		return auxIntToInt16(r.nums[5])&15 == 15
	case 1518:
		return auxIntToInt8(r.nums[5])&15 == 15
	case 1519:
		return auxIntToInt64(r.nums[4])&15 == 0
	case 1520:
		return auxIntToInt32(r.nums[4])&15 == 0
	case 1521:
		return auxIntToInt16(r.nums[4])&15 == 0
	case 1522:
		return auxIntToInt8(r.nums[4])&15 == 0
	case 1523:
		return auxIntToInt64(r.nums[3])&15 == 0
	case 1524:
		return auxIntToInt32(r.nums[3])&15 == 0
	case 1525:
		return auxIntToInt16(r.nums[3])&15 == 0
	case 1526:
		return auxIntToInt8(r.nums[3])&15 == 0
	case 1527:
		return r.values[3].Type.Size() == 8 && r.values[4].Type.Size() == 8
	case 1528:
		return r.values[3].Type.Size() == 4 && r.values[4].Type.Size() == 4
	case 1529:
		return r.values[3].Type.Size() == 2 && r.values[4].Type.Size() == 2
	case 1530:
		return r.values[3].Type.Size() == 1 && r.values[4].Type.Size() == 1
	case 1531:
		return auxIntToInt32(r.nums[2])%32 == 0
	case 1532:
		return auxIntToInt64(r.nums[4])&31 == 31
	case 1533:
		return auxIntToInt32(r.nums[4])&31 == 31
	case 1534:
		return auxIntToInt16(r.nums[4])&31 == 31
	case 1535:
		return auxIntToInt8(r.nums[4])&31 == 31
	case 1536:
		return auxIntToInt64(r.nums[5])&31 == 31
	case 1537:
		return auxIntToInt32(r.nums[5])&31 == 31
	case 1538:
		return auxIntToInt16(r.nums[5])&31 == 31
	case 1539:
		return auxIntToInt8(r.nums[5])&31 == 31
	case 1540:
		return auxIntToInt64(r.nums[4])&31 == 0
	case 1541:
		return auxIntToInt32(r.nums[4])&31 == 0
	case 1542:
		return auxIntToInt16(r.nums[4])&31 == 0
	case 1543:
		return auxIntToInt8(r.nums[4])&31 == 0
	case 1544:
		return auxIntToInt64(r.nums[3])&31 == 0
	case 1545:
		return auxIntToInt16(r.nums[3])&31 == 0
	case 1546:
		return auxIntToInt8(r.nums[3])&31 == 0
	case 1547:
		return auxIntToInt64(r.nums[2])%64 == 0
	case 1548:
		return auxIntToInt64(r.nums[4])&63 == 63
	case 1549:
		return auxIntToInt32(r.nums[4])&63 == 63
	case 1550:
		return auxIntToInt16(r.nums[4])&63 == 63
	case 1551:
		return auxIntToInt8(r.nums[4])&63 == 63
	case 1552:
		return auxIntToInt64(r.nums[5])&63 == 63
	case 1553:
		return auxIntToInt32(r.nums[5])&63 == 63
	case 1554:
		return auxIntToInt16(r.nums[5])&63 == 63
	case 1555:
		return auxIntToInt8(r.nums[5])&63 == 63
	case 1556:
		return auxIntToInt64(r.nums[4])&63 == 0
	case 1557:
		return auxIntToInt32(r.nums[4])&63 == 0
	case 1558:
		return auxIntToInt16(r.nums[4])&63 == 0
	case 1559:
		return auxIntToInt8(r.nums[4])&63 == 0
	case 1560:
		return auxIntToInt64(r.nums[3])&63 == 0
	case 1561:
		return auxIntToInt16(r.nums[3])&63 == 0
	case 1562:
		return auxIntToInt8(r.nums[3])&63 == 0
	case 1563:
		return auxIntToInt8(r.nums[2])%8 == 0
	case 1564:
		return auxIntToInt64(r.nums[4])&7 == 7
	case 1565:
		return auxIntToInt32(r.nums[4])&7 == 7
	case 1566:
		return auxIntToInt16(r.nums[4])&7 == 7
	case 1567:
		return auxIntToInt8(r.nums[4])&7 == 7
	case 1568:
		return auxIntToInt64(r.nums[5])&7 == 7
	case 1569:
		return auxIntToInt32(r.nums[5])&7 == 7
	case 1570:
		return auxIntToInt16(r.nums[5])&7 == 7
	case 1571:
		return auxIntToInt8(r.nums[5])&7 == 7
	case 1572:
		return auxIntToInt64(r.nums[4])&7 == 0
	case 1573:
		return auxIntToInt32(r.nums[4])&7 == 0
	case 1574:
		return auxIntToInt16(r.nums[4])&7 == 0
	case 1575:
		return auxIntToInt8(r.nums[4])&7 == 0
	case 1576:
		return auxIntToInt64(r.nums[3])&7 == 0
	case 1577:
		return auxIntToInt32(r.nums[3])&7 == 0
	case 1578:
		return auxIntToInt16(r.nums[3])&7 == 0
	case 1579:
		return auxIntToInt8(r.nums[3])&7 == 0
	case 1580:
		return auxIntToInt64(r.nums[3]) == (15)
	case 1581:
		return auxIntToInt64(r.nums[4]) == (8)
	case 1582:
		return auxIntToInt64(r.nums[3]) == (31)
	case 1583:
		return auxIntToInt64(r.nums[3]) == (24)
	case 1584:
		return auxIntToInt64(r.nums[4]) == (24)
	case 1585:
		return auxIntToInt64(r.nums[3]) == (16)
	case 1586:
		return auxIntToInt64(r.nums[4]) == (16)
	case 1587:
		return auxIntToInt64(r.nums[3]) == (56)
	case 1588:
		return auxIntToInt64(r.nums[4]) == (56)
	case 1589:
		return auxIntToInt64(r.nums[3]) == (48)
	case 1590:
		return auxIntToInt64(r.nums[4]) == (48)
	case 1591:
		return auxIntToInt64(r.nums[3]) == (32)
	case 1592:
		return auxIntToInt64(r.nums[4]) == (32)
	case 1593:
		return auxIntToInt64(r.nums[3]) == (7)
	case 1594:
		return isInlinableMemclr(r.f.Config, int64(auxIntToInt64(r.nums[3]))) && isSameCall(auxToCall(r.aux[1]), "runtime.memclrNoHeapPointers") && r.values[1].Uses == 1 && clobber(r.values[1])
	case 1595:
		return isInlinableMemclr(r.f.Config, int64(auxIntToInt32(r.nums[3]))) && isSameCall(auxToCall(r.aux[1]), "runtime.memclrNoHeapPointers") && r.values[1].Uses == 1 && clobber(r.values[1])
	case 1596:
		return auxIntToInt64(r.nums[3]) >= 0 && isSameCall(auxToCall(r.aux[1]), "runtime.memmove") && r.values[2].Uses == 1 && r.values[4].Uses == 1 && r.values[6].Uses == 1 && isInlinableMemmove(r.values[7], r.values[5], int64(auxIntToInt64(r.nums[3])), r.f.Config) && clobber(r.values[2], r.values[4], r.values[6], r.values[1])
	case 1597:
		return auxIntToInt32(r.nums[3]) >= 0 && isSameCall(auxToCall(r.aux[1]), "runtime.memmove") && r.values[2].Uses == 1 && r.values[4].Uses == 1 && r.values[6].Uses == 1 && isInlinableMemmove(r.values[7], r.values[5], int64(auxIntToInt32(r.nums[3])), r.f.Config) && clobber(r.values[2], r.values[4], r.values[6], r.values[1])
	case 1598:
		return auxIntToInt64(r.nums[4]) >= 0 && r.values[1].Uses == 1 && isSameCall(auxToCall(r.aux[1]), "runtime.memmove") && isInlinableMemmove(r.values[2], r.values[3], int64(auxIntToInt64(r.nums[4])), r.f.Config) && clobber(r.values[1])
	case 1599:
		return auxIntToInt32(r.nums[4]) >= 0 && r.values[1].Uses == 1 && isSameCall(auxToCall(r.aux[1]), "runtime.memmove") && isInlinableMemmove(r.values[2], r.values[3], int64(auxIntToInt32(r.nums[4])), r.f.Config) && clobber(r.values[1])
	case 1600:
		return needRaceCleanup(auxToCall(r.aux[1]), r.values[1]) && clobber(r.values[1])
	case 1601:
		return r.values[0].Type.IsInteger() && (isSameCall(auxToCall(r.aux[1]), "runtime.growslice") || isSameCall(auxToCall(r.aux[1]), "runtime.growsliceNoAlias"))
	case 1602:
		return isSameCall(auxToCall(r.aux[1]), "runtime.cmpstring") && isSameCall(auxToCall(r.aux[5]), "runtime.cmpstring")
	case 1603:
		return r.values[1].Uses == 1 && isSameCall(auxToCall(r.aux[1]), "runtime.cmpstring") && clobber(r.values[1])
	case 1604:
		return auxIntToInt64(r.nums[3]) >= 16
	case 1605:
		return auxIntToInt64(r.nums[3]) >= 48
	case 1606:
		return auxIntToInt64(r.nums[3]) >= 32
	case 1607:
		return auxIntToInt64(r.nums[3]) >= 8
	case 1608:
		return auxIntToInt64(r.nums[3]) >= 24
	case 1609:
		return auxIntToInt64(r.nums[3]) >= 56
	case 1610:
		return (isSameCall(auxToCall(r.aux[2]), "runtime.growslice") || isSameCall(auxToCall(r.aux[2]), "runtime.growsliceNoAlias"))
	case 1611:
		return auxIntToInt64(r.nums[6]) > 0
	case 1612:
		return auxIntToInt32(r.nums[6]) > 0
	case 1613:
		return !math.IsNaN(math.Sqrt(auxIntToFloat64(r.nums[1])))
	case 1614:
		return isSameCall(auxToCall(r.aux[0]), "runtime.memequal") && isSamePtr(r.values[1], r.values[2])
	case 1615:
		return isSameCall(auxToCall(r.aux[0]), "runtime.memequal") && symIsRO(auxToSym(r.aux[2]))
	case 1616:
		return isSameCall(auxToCall(r.aux[0]), "runtime.memequal") && symIsRO(auxToSym(r.aux[1]))
	case 1617:
		return auxIntToInt64(r.nums[4]) == (2)
	case 1618:
		return isSameCall(auxToCall(r.aux[0]), "runtime.memequal") && symIsRO(auxToSym(r.aux[2])) && canLoadUnaligned(r.f.Config)
	case 1619:
		return isSameCall(auxToCall(r.aux[0]), "runtime.memequal") && symIsRO(auxToSym(r.aux[1])) && canLoadUnaligned(r.f.Config)
	case 1620:
		return auxIntToInt64(r.nums[4]) == (4)
	case 1621:
		return isSameCall(auxToCall(r.aux[0]), "runtime.memequal") && symIsRO(auxToSym(r.aux[2])) && canLoadUnaligned(r.f.Config) && r.f.Config.PtrSize == 8
	case 1622:
		return isSameCall(auxToCall(r.aux[0]), "runtime.memequal") && symIsRO(auxToSym(r.aux[1])) && canLoadUnaligned(r.f.Config) && r.f.Config.PtrSize == 8
	case 1623:
		return auxIntToInt64(r.nums[4]) == (3)
	case 1624:
		return auxIntToInt64(r.nums[4]) == (5)
	case 1625:
		return auxIntToInt64(r.nums[4]) == (6)
	case 1626:
		return auxIntToInt64(r.nums[4]) == (7)
	case 1627:
		return isSameCall(auxToCall(r.aux[0]), "runtime.memequal")
	case 1628:
		return isSameCall(auxToCall(r.aux[0]), "runtime.makeslice")
	case 1629:
		return isSameCall(auxToCall(r.aux[0]), "runtime.efaceeq") && isDirectAndComparableType(r.values[1]) && clobber(r.values[0])
	case 1630:
		return isSameCall(auxToCall(r.aux[0]), "runtime.ifaceeq") && isDirectAndComparableIface(r.values[1]) && clobber(r.values[0])
	case 1631:
		return auxIntToInt64(r.nums[8]) == (1)
	case 1632:
		return (isSameCall(auxToCall(r.aux[0]), "runtime.mapaccess1_faststr") || isSameCall(auxToCall(r.aux[0]), "runtime.mapaccess2_faststr") || isSameCall(auxToCall(r.aux[0]), "runtime.mapdelete_faststr")) && isSameCall(auxToCall(r.aux[4]), "runtime.slicebytetostring") && r.values[3].Uses == 1 && r.values[4].Uses == 2 && resetCopy(r.values[8], r.values[7]) && clobber(r.values[4]) && clobber(r.values[3])
	case 1633:
		return auxIntToInt64(r.nums[7]) == (1)
	case 1634:
		return isSameCall(auxToCall(r.aux[0]), "unique.Make[go.shape.string]") && isSameCall(auxToCall(r.aux[3]), "runtime.slicebytetostring") && r.values[2].Uses == 1 && r.values[3].Uses == 2 && resetCopy(r.values[7], r.values[6]) && clobber(r.values[3]) && clobber(r.values[2])
	case 1635:
		return isSamePtr(r.values[1], r.values[3]) && r.types[2].Size() == auxToType(r.aux[0]).Size()
	case 1636:
		return isSamePtr(r.values[1], r.values[3]) && r.types[2].Size() == auxToType(r.aux[0]).Size() && disjoint(r.values[1], auxToType(r.aux[0]).Size(), r.values[6], auxToType(r.aux[5]).Size())
	case 1637:
		return isSamePtr(r.values[1], r.values[3]) && r.types[2].Size() == auxToType(r.aux[0]).Size() && disjoint(r.values[1], auxToType(r.aux[0]).Size(), r.values[6], auxToType(r.aux[5]).Size()) && disjoint(r.values[1], auxToType(r.aux[0]).Size(), r.values[8], auxToType(r.aux[7]).Size())
	case 1638:
		return isSamePtr(r.values[1], r.values[3]) && r.types[2].Size() == auxToType(r.aux[0]).Size() && disjoint(r.values[1], auxToType(r.aux[0]).Size(), r.values[6], auxToType(r.aux[5]).Size()) && disjoint(r.values[1], auxToType(r.aux[0]).Size(), r.values[8], auxToType(r.aux[7]).Size()) && disjoint(r.values[1], auxToType(r.aux[0]).Size(), r.values[10], auxToType(r.aux[9]).Size())
	case 1639:
		return isConstZero(r.values[3]) && auxIntToInt64(r.nums[1]) >= 0 && auxToType(r.aux[0]).Size()+auxIntToInt64(r.nums[1]) <= auxIntToInt64(r.nums[4]) && isSamePtr(r.values[2], r.values[5])
	case 1640:
		return isConstZero(r.values[3]) && auxIntToInt64(r.nums[1]) >= 0 && auxToType(r.aux[0]).Size()+auxIntToInt64(r.nums[1]) <= auxIntToInt64(r.nums[6]) && isSamePtr(r.values[2], r.values[7]) && disjoint(r.values[1], auxToType(r.aux[0]).Size(), r.values[5], auxToType(r.aux[4]).Size())
	case 1641:
		return isConstZero(r.values[3]) && auxIntToInt64(r.nums[1]) >= 0 && auxToType(r.aux[0]).Size()+auxIntToInt64(r.nums[1]) <= auxIntToInt64(r.nums[8]) && isSamePtr(r.values[2], r.values[9]) && disjoint(r.values[1], auxToType(r.aux[0]).Size(), r.values[5], auxToType(r.aux[4]).Size()) && disjoint(r.values[1], auxToType(r.aux[0]).Size(), r.values[7], auxToType(r.aux[6]).Size())
	case 1642:
		return isConstZero(r.values[3]) && auxIntToInt64(r.nums[1]) >= 0 && auxToType(r.aux[0]).Size()+auxIntToInt64(r.nums[1]) <= auxIntToInt64(r.nums[10]) && isSamePtr(r.values[2], r.values[11]) && disjoint(r.values[1], auxToType(r.aux[0]).Size(), r.values[5], auxToType(r.aux[4]).Size()) && disjoint(r.values[1], auxToType(r.aux[0]).Size(), r.values[7], auxToType(r.aux[6]).Size()) && disjoint(r.values[1], auxToType(r.aux[0]).Size(), r.values[9], auxToType(r.aux[8]).Size())
	case 1643:
		return !CanSSA(auxToType(r.aux[0]))
	case 1644:
		return isConstZero(r.values[3]) && isMalloc(r.values[2].Aux)
	case 1645:
		return isConstZero(r.values[4]) && isMalloc(r.values[3].Aux)
	case 1646:
		return r.values[4].Uses == 1 && r.values[8].Uses == 1 && auxIntToInt64(r.nums[1]) == auxToType(r.aux[4]).Size() && auxIntToInt64(r.nums[8]) == auxToType(r.aux[4]).Size()+auxToType(r.aux[0]).Size() && isSamePtr(r.values[2], r.values[6]) && isSamePtr(r.values[6], r.values[9]) && clobber(r.values[4], r.values[8])
	case 1647:
		return r.values[4].Uses == 1 && r.values[8].Uses == 1 && r.values[12].Uses == 1 && auxIntToInt64(r.nums[5]) == auxToType(r.aux[8]).Size() && auxIntToInt64(r.nums[1])-auxIntToInt64(r.nums[5]) == auxToType(r.aux[4]).Size() && auxIntToInt64(r.nums[12]) == auxToType(r.aux[8]).Size()+auxToType(r.aux[4]).Size()+auxToType(r.aux[0]).Size() && isSamePtr(r.values[2], r.values[6]) && isSamePtr(r.values[6], r.values[10]) && isSamePtr(r.values[10], r.values[13]) && clobber(r.values[4], r.values[8], r.values[12])
	case 1648:
		return r.values[4].Uses == 1 && r.values[8].Uses == 1 && r.values[12].Uses == 1 && r.values[16].Uses == 1 && auxIntToInt64(r.nums[9]) == auxToType(r.aux[12]).Size() && auxIntToInt64(r.nums[5])-auxIntToInt64(r.nums[9]) == auxToType(r.aux[8]).Size() && auxIntToInt64(r.nums[1])-auxIntToInt64(r.nums[5]) == auxToType(r.aux[4]).Size() && auxIntToInt64(r.nums[16]) == auxToType(r.aux[12]).Size()+auxToType(r.aux[8]).Size()+auxToType(r.aux[4]).Size()+auxToType(r.aux[0]).Size() && isSamePtr(r.values[2], r.values[6]) && isSamePtr(r.values[6], r.values[10]) && isSamePtr(r.values[10], r.values[14]) && isSamePtr(r.values[14], r.values[17]) && clobber(r.values[4], r.values[8], r.values[12], r.values[16])
	case 1649:
		return !CanSSA(r.types[1])
	case 1650:
		return r.values[1].Op != OpConst16
	case 1651:
		return (r.values[4].Op != OpConst16 && r.values[1].Op != OpConst16)
	case 1652:
		return (r.values[3].Op != OpConst16 && r.values[1].Op != OpConst16)
	case 1653:
		return (r.values[3].Op != OpConst16 && r.values[4].Op != OpConst16)
	case 1654:
		return (r.values[2].Op != OpConst16 && r.values[4].Op != OpConst16)
	case 1655:
		return r.values[1].Op != OpConst32
	case 1656:
		return (r.values[4].Op != OpConst32 && r.values[1].Op != OpConst32)
	case 1657:
		return (r.values[3].Op != OpConst32 && r.values[1].Op != OpConst32)
	case 1658:
		return (r.values[3].Op != OpConst32 && r.values[4].Op != OpConst32)
	case 1659:
		return (r.values[2].Op != OpConst32 && r.values[4].Op != OpConst32)
	case 1660:
		return auxIntToFloat32(r.nums[1])-auxIntToFloat32(r.nums[2]) == auxIntToFloat32(r.nums[1])-auxIntToFloat32(r.nums[2])
	case 1661:
		return r.values[1].Op != OpConst64
	case 1662:
		return (r.values[4].Op != OpConst64 && r.values[1].Op != OpConst64)
	case 1663:
		return (r.values[3].Op != OpConst64 && r.values[1].Op != OpConst64)
	case 1664:
		return (r.values[3].Op != OpConst64 && r.values[4].Op != OpConst64)
	case 1665:
		return (r.values[2].Op != OpConst64 && r.values[4].Op != OpConst64)
	case 1666:
		return auxIntToFloat64(r.nums[1])-auxIntToFloat64(r.nums[2]) == auxIntToFloat64(r.nums[1])-auxIntToFloat64(r.nums[2])
	case 1667:
		return r.values[1].Op != OpConst8
	case 1668:
		return (r.values[4].Op != OpConst8 && r.values[1].Op != OpConst8)
	case 1669:
		return (r.values[3].Op != OpConst8 && r.values[1].Op != OpConst8)
	case 1670:
		return (r.values[3].Op != OpConst8 && r.values[4].Op != OpConst8)
	case 1671:
		return (r.values[2].Op != OpConst8 && r.values[4].Op != OpConst8)
	case 1672:
		return auxIntToInt16(r.nums[2])&0xFF == 0xFF
	case 1673:
		return auxIntToInt32(r.nums[2])&0xFFFF == 0xFFFF
	case 1674:
		return auxIntToInt32(r.nums[2])&0xFF == 0xFF
	case 1675:
		return auxIntToInt64(r.nums[2])&0xFFFF == 0xFFFF
	case 1676:
		return auxIntToInt64(r.nums[2])&0xFFFFFFFF == 0xFFFFFFFF
	case 1677:
		return auxIntToInt64(r.nums[2])&0xFF == 0xFF
	case 1678:
		return isMalloc(r.values[2].Aux)
	case 1679:
		return isSamePtr(r.values[1], r.values[4]) && r.values[2].Uses == 1 && auxIntToInt64(r.nums[0]) >= auxIntToInt64(r.nums[3])+auxToType(r.aux[2]).Size() && clobber(r.values[2])
	case 1680:
		return auxIntToInt64(r.nums[2]) == (auxIntToInt64(r.nums[0]))
	case 1681:
		return auxToType(r.aux[2]) == (auxToType(r.aux[0]))
	case 1682:
		return r.values[2].Uses == 1 && isSamePtr(r.values[1], r.values[3]) && clobber(r.values[2])
	case 1683:
		return r.values[3].Uses == 1 && r.values[2].Uses == 1 && isSamePtr(r.values[1], r.values[4]) && clobber(r.values[3], r.values[2])
	case 1684:
		return auxIntToBool(r.nums[1])
	case 1685:
		return !auxIntToBool(r.nums[1])
	}
	panic("invalid GoML rule expression")
}
func (r *GoMLRewrite) ruleType(id uint16) *types.Type {
	switch id {
	case 0:
		return types.TypeFlags
	case 1:
		return r.values[0].Type
	case 2:
		return (&r.f.Config.Types).UInt32
	case 3:
		return (&r.f.Config.Types).Int16
	case 4:
		return (&r.f.Config.Types).UInt16
	case 5:
		return (&r.f.Config.Types).Uintptr
	case 6:
		return r.types[0]
	case 7:
		return (&r.f.Config.Types).UInt8
	case 8:
		return types.TypeMem
	case 9:
		return r.values[1].Type
	case 10:
		return r.values[2].Type
	case 11:
		return (&r.f.Config.Types).Float32
	case 12:
		return (&r.f.Config.Types).Float64
	case 13:
		return types.NewTuple((&r.f.Config.Types).UInt32, types.TypeFlags)
	case 14:
		return (&r.f.Config.Types).UInt64
	case 15:
		return types.NewTuple((&r.f.Config.Types).UInt64, types.TypeFlags)
	case 16:
		return r.types[1]
	case 17:
		return r.types[2]
	case 18:
		return (&r.f.Config.Types).Bool
	case 19:
		return types.TypeMask
	case 20:
		return types.TypeVec128
	case 21:
		return (&r.f.Config.Types).Mask
	case 22:
		return types.NewTuple((&r.f.Config.Types).UInt32, types.TypeMem)
	case 23:
		return types.NewTuple((&r.f.Config.Types).UInt64, types.TypeMem)
	case 24:
		return types.NewTuple((&r.f.Config.Types).UInt8, types.TypeMem)
	case 25:
		return types.NewTuple((&r.f.Config.Types).BytePtr, types.TypeMem)
	case 26:
		return types.TypeVec256
	case 27:
		return types.TypeVec512
	case 28:
		return (&r.f.Config.Types).Int32
	case 29:
		return (&r.f.Config.Types).Int64
	case 30:
		return types.NewTuple((&r.f.Config.Types).Int16, (&r.f.Config.Types).Int16)
	case 31:
		return types.NewTuple((&r.f.Config.Types).UInt16, (&r.f.Config.Types).UInt16)
	case 32:
		return types.NewTuple((&r.f.Config.Types).Int32, (&r.f.Config.Types).Int32)
	case 33:
		return types.NewTuple((&r.f.Config.Types).UInt32, (&r.f.Config.Types).UInt32)
	case 34:
		return types.NewTuple((&r.f.Config.Types).Int64, (&r.f.Config.Types).Int64)
	case 35:
		return types.NewTuple((&r.f.Config.Types).UInt64, (&r.f.Config.Types).UInt64)
	case 36:
		return types.TypeInt128
	case 37:
		return r.values[3].Type
	case 38:
		return r.values[4].Type
	case 39:
		return r.values[5].Type
	case 40:
		return (&r.f.Config.Types).Int
	case 41:
		return (&r.f.Config.Types).UInt32Ptr
	case 42:
		return r.types[1].FieldType(0)
	case 43:
		return (&r.f.Config.Types).Int8
	case 44:
		return types.NewTuple((&r.f.Config.Types).Int64, types.TypeFlags)
	case 45:
		return types.NewTuple((&r.f.Config.Types).Int, types.TypeFlags)
	case 46:
		return types.NewTuple((&r.f.Config.Types).Float32, types.TypeFlags)
	case 47:
		return types.NewTuple((&r.f.Config.Types).Float64, types.TypeFlags)
	case 48:
		return r.types[5]
	case 49:
		return r.values[0].Type.PtrTo()
	case 50:
		return (&r.f.Config.Types).Float32Ptr
	case 51:
		return (&r.f.Config.Types).Float64Ptr
	case 52:
		return (&r.f.Config.Types).BytePtr
	case 53:
		return (&r.f.Config.Types).BytePtrPtr
	case 54:
		return (&r.f.Config.Types).IntPtr
	case 55:
		return r.types[0].Elem().PtrTo()
	case 56:
		return r.types[1].Elem().PtrTo()
	case 57:
		return (&r.f.Config.Types).Int32Ptr
	case 58:
		return r.values[3].Type.PtrTo()
	case 59:
		return r.values[4].Type.PtrTo()
	case 60:
		return r.types[3]
	case 61:
		return types.Types[types.TUINT8]
	case 62:
		return r.values[0].Type.Elem().PtrTo()
	case 63:
		return r.types[0].FieldType(0)
	case 64:
		return r.types[0].FieldType(1)
	case 65:
		return r.types[0].Elem()
	case 66:
		return types.Types[types.TUINT64]
	case 67:
		return r.types[4]
	case 68:
		return r.types[8]
	case 69:
		return r.types[12]
	case 70:
		return r.types[16]
	case 71:
		return r.types[9]
	case 72:
		return r.types[13]
	case 73:
		return r.types[17]
	case 74:
		return r.values[0].Type.FieldType(0)
	case 75:
		return (&r.f.Config.Types).String
	}
	panic("invalid GoML rule expression")
}
func (r *GoMLRewrite) ruleValue(id uint16) *Value {
	switch id {
	case 0:
		return mulStrengthReduce32(r.values[0], r.values[1], auxIntToInt32(r.nums[0]))
	case 1:
		return mulStrengthReduce(r.values[0], r.values[1], int64(auxIntToInt32(r.nums[0])))
	case 2:
		return r.values[2].Args[0]
	case 3:
		return flagArg(r.values[4])
	case 4:
		return flagArg(r.values[3])
	case 5:
		return mulStrengthReduce(r.values[0], r.values[1], auxIntToInt64(r.nums[2]))
	case 6:
		return mulStrengthReduce32(r.values[0], r.values[1], int32(auxIntToInt64(r.nums[2])))
	case 7:
		return convertPPC64OpToOpCC(r.values[1])
	case 8:
		return r.values[0].Args[len(r.values[0].Args)-1]
	case 9:
		return imakeOfStructMake(r.values[0])
	case 10:
		return rewriteStructStore(r.values[0])
	case 11:
		return r.values[1].Args[auxIntToInt64(r.nums[0])]
	case 12:
		return devirtLECall(r.values[0], auxToSym(r.aux[1]).(*obj.LSym))
	case 13:
		return rewriteStructLoad(r.values[0])
	case 14:
		return rewriteFixedLoad(r.values[0], auxToSym(r.aux[1]), r.values[2], 0)
	case 15:
		return rewriteFixedLoad(r.values[0], auxToSym(r.aux[2]), r.values[3], 0)
	case 16:
		return rewriteFixedLoad(r.values[0], auxToSym(r.aux[3]), r.values[4], 0)
	case 17:
		return rewriteFixedLoad(r.values[0], auxToSym(r.aux[4]), r.values[5], 0)
	case 18:
		return rewriteFixedLoad(r.values[0], auxToSym(r.aux[2]), r.values[3], auxIntToInt64(r.nums[1]))
	case 19:
		return rewriteFixedLoad(r.values[0], auxToSym(r.aux[3]), r.values[4], auxIntToInt64(r.nums[1]))
	case 20:
		return rewriteFixedLoad(r.values[0], auxToSym(r.aux[4]), r.values[5], auxIntToInt64(r.nums[1]))
	case 21:
		return rewriteFixedLoad(r.values[0], auxToSym(r.aux[5]), r.values[6], auxIntToInt64(r.nums[1]))
	}
	panic("invalid GoML rule expression")
}
