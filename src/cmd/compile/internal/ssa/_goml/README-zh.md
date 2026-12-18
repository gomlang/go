# Go SSA 的值类型与阶段类型

[English](README.md)

实验性的 GoML 驱动器在 [ssa.Compile](../compile.go) 内运行。它从插入 Phi 节点之后开始接管
SSA 编译流程，完成各阶段的处理后，将同一个原生 Go SSA 函数交给机器码生成器。
输入可以来自 Go 编译器的默认路径，也可以来自 [GoML Typed IR](../../ssagen/_typedir/README.md)。

每个编译阶段都有独立的函数类型，例如 `ScheduledFunction` 和 `FlaggedFunction`。
通用 SSA 的值也有具体类型，例如 `I32` 表示 32 位整数，`Ptr32` 表示指向这类整数的指针，
`Mem` 表示内存状态。这里的 `GenericFunction` 指尚未开始架构相关转换的初始 SSA 阶段。

## 快速开始

在这份 Go 源码树的根目录执行以下命令。使用现有的 Go 生成文件即可构建和运行编译器，
无需额外安装 GoML 工具链。

```sh
./bin/go install cmd/compile
example=src/cmd/compile/internal/test/testdata/typedir_opt.go
./bin/go run -gcflags='-d=typedir=1,gomlssa=23,ssa/check/on' "$example"
./bin/go tool compile -p main -l -c=1 -d=gomlssa=31 -o /dev/null "$example" |
    grep '^GoML SSA for foldChain '
```

第一条示例命令同时启用前端 Typed IR、GoML SSA 和 Go 原生 SSA 校验。
第二条单独启用 GoML SSA，按执行顺序列出 `foldChain` 的阶段、pass、图版本号和累计改写次数。

### `-d=gomlssa` 选项

默认值 `0` 和单独使用 `32` 都走原生 Go SSA 驱动器。其余组合会启用 GoML 驱动器，并在每个类型化阶段的边界校验图。
该选项使用位掩码，可以将所需功能对应的数值相加。

| 数值 | 功能 |
| --- | --- |
| `1` | 启用额外的整数、内存、边界检查优化和 AMD64 自动向量化。 |
| `2` | 每个已启用的 pass 结束后，都导入并校验 SSA 图。 |
| `4` | 将每份通过校验的快照写回原生函数，重建 SSA 图。 |
| `8` | 打印每份通过校验的快照及其阶段、pass、图版本号和累计改写次数。 |
| `16` | 用 GoML 实现执行所有已启用的 SSA pass。 |
| `32` | 每个 pass 后向标准错误输出一行 `SSA-PASS` 指纹，供跨编译比较。 |
| `64` | 以调度后的函数为基准，用符号值校验寄存器分配。 |

用 `16` 运行 GoML pass，用 `22` 额外逐 pass 校验和回写。用 `23` 再启用额外优化。
用 `32` 与 `54` 比较原生和 GoML 的逐 pass 结果，双方都关闭额外优化。

常用组合有 `6`、`7` 和 `15`。用 `6` 逐 pass 验证往返转换，期间不执行 GoML 优化。
用 `7` 在相同的校验和回写流程中启用优化。用 `15` 还可以查看完整的图快照。

`-d=ssa/check/on` 独立启用 Go 原生校验，并在调度前随机打乱块内值的顺序。
`-N` 和禁用单个 pass 的选项仍然生效。逐 pass 校验的开销随检查的图的总规模增加。
可以用 `-gcflags` 的包匹配模式限制检查范围，例如 `-gcflags='mypkg/...=-d=gomlssa=22'`。

## 执行 SSA pass

[passes.goml](ir/passes.goml) 覆盖 [compile.go](../compile.go) 中的 57 个入口。重复出现的
死代码消除、通用重写等共用算法。启用位 `16` 后，[GoMLHost.Step](../goml_bridge.go) 仅替换本次调用的
`pass.fn`，沿用编译器原有的选择、计时、调试和检查逻辑。查不到实现会报错。
[TestGoMLPassCoverage](../goml_pass_test.go) 也检查本机默认关闭的实验性 pass。

| 算法 | GoML 实现 | 复用的 Go 能力 |
| --- | --- | --- |
| 通用优化和指令选择 | [重写循环](ir/pass_rewrite.goml) 控制迭代、拷贝链、Phi 简化和无用节点清理，[GoML 匹配器](ir/rewrite_rules.goml) 匹配并改写块和值。 | 规则内嵌的 Go 表达式和原生 SSA 节点操作。 |
| 值与控制流优化 | [CSE](ir/pass_cse.goml) 细分等价类，[SCCP](ir/pass_propagate.goml) 合并可达输入的常量，[prove](ir/pass_prove.goml) 按支配树维护条件。 | 排序、事实表和局部改写。 |
| 调用和写屏障 | [调用展开](ir/pass_expand.goml) 安排参数、结果及调用的改写顺序。[写屏障](ir/pass_wb.goml) 判断指针写入、检查已清零区域并划分写入序列。 | ABI 拆分、清零区域分析和运行时屏障序列生成。 |
| 后端 | [布局](ir/pass_place.goml)、[调度](ir/pass_schedule.goml)、[标志寄存器](ir/pass_sched_flags.goml)、[寄存器分配](ir/pass_regalloc.goml) 和 [Phi 合流](ir/pass_merge.goml)。 | ABI 和寄存器约束表、寄存器状态及位置记录、图和缓存操作。 |

这些 pass 会在一次遍历中增加和移动节点。[生成的绑定](ir/bindings_generated.goml) 在 IR 包内提供仅限当前 pass 的
可变视图，迭代时保留切片边界。跨 pass 传递的阶段类型仍通过版本号校验。两条路径共享上表中的辅助逻辑，
逐阶段差分无法单独检出共享实现中的相同错误。下方的整程序执行和解释器测试分别提供可观测结果和通用指令语义的检查。

仅 IR 包声明需要访问的原生 Go 字段。`Value.Args` 提供指针切片的只读视图，替换操作数时
调用 `SetArg` 来维护使用计数。[清单](goml.toml) 指定 `goml bind-go` 需要绑定的
Go 字段、方法、函数和常量。[genops.go](genops.go) 生成快照编码和回放使用的
数字操作码与块类型表。

### 重写规则

启用位 `16` 后，GoML 选择并执行通用优化、整除判定、除法与取余、分解、降级、后期降级和加载拆分规则。
SCCP 在临时值上运行同一套通用规则。寻址模式和标志寄存器分配直接调用拆分规则。默认编译器仍提供原生对照路径。

两条路径共用[规则源文件](../_gen/generic.rules)。
[生成器](../_gen/gomlrules.go)将展开后的规则编译成 [GoML 函数](ir/rules_generated.goml)。
每个 pass 选择一对分别处理值和基本块的函数。它们根据生成 `opGen.go` 时分配的编号分派，
按源码顺序尝试候选规则。没有后期降级规则的目标跳过该 pass。

检查和改图步骤相同的规则共用一个函数。函数参数区分 `LiveOp`、`LiveBlockKind` 和表达式编号。
可交换运算通过嵌套循环尝试两种操作数顺序。检查失败时继续最内层循环，或向调用方返回 false。
每个宿主独立复用一个工作区，保存捕获的 SSA 值、类型和辅助数据，重置根节点后仍可读取。
[Go 适配器](../goml_rules_generated.go)负责求值规则内嵌的 Go 表达式，包括条件、类型计算和目标架构特有的辅助函数。

[手写 GoML 规则](ir/rewrite_word.goml)处理整数常量折叠、单位元、吸收元、重复操作数、公因式提取和条件取反。
例如，`FoldBinary(IntAdd)` 计算和，截取运算位宽对应的低位，再做符号扩展。
`FactorProducts` 在两个乘积中找到相同的 SSA 值后才创建加法节点。
只有当展开后的模式和结果完全匹配且没有附加条件时，生成器才在该规则原来的位置调用手写实现。
从 `Add64` 到 `AMD64ADDQ` 这类只需更换操作码的规则调用 [rw_change_op](ir/rewrite_rules.goml)，保留原有操作数。

[规则测试](../goml_rewrite_rules_test.go)分别统计各规则集的值和基本块候选数，与原生实现的成功路径数比较，
并验证整数溢出和附加条件失败时的回溯行为。

### 寄存器分配

分配器使用 Go 的 `register`、`regMask` 和 `ID` 表示寄存器编号、掩码和 SSA 索引。
`RegNone` 绑定 Go 常量 `noRegister`。分配器直接读取寄存器和 SSA 值的状态，
在 Go 后端使用的同一个 `*regAllocState` 上调用 `assignReg` 和 `freeReg`。

开启 `-d=gomlssa=16` 后，[分配器](ir/pass_regalloc.goml) 在调度好的图上做线性扫描。
默认路径仍使用 [Go 分配器](../regalloc.go)，便于在相同的调度结果上比较两种实现。

1. [全局活性](ir/pass_regflow.goml) 沿前驱传播下次使用距离，处理 Phi 的边上使用和循环中无法避开的调用。
   [偏好传播](ir/pass_regprefs.goml) 在全局迭代和块内逆向扫描中复用同一套规则。
2. [Phi 合流](ir/pass_merge.goml) 选择主前驱并确定块入口位置。[逐指令分配](ir/pass_regassign.goml)
   先固定已就位的输入，再分配其他输入、临时寄存器和结果。双地址指令优先覆盖不再使用的操作数。
   [寄存器选择](ir/pass_regcore.goml) 优先用空闲寄存器，必要时淘汰下次使用最远的值。
   使用列表按原始值索引，实际操作数可以是新插入的拷贝、重载或重新计算的值。
3. [溢出放置](ir/pass_regspill.goml) 按所有重载的支配区间选择存储位置。
   [栈槽活性和干涉](ir/pass_regspill_live.goml) 决定哪些值可以[复用栈槽](ir/pass_regspill_slots.goml)。
4. [合流边搬移](ir/pass_regedge.goml) 使各前驱满足入口位置要求。平行拷贝成环时会使用临时寄存器，
   必要时借用栈槽。最后清除未使用的拷贝。

Go 端保留目标寄存器集合、调用约定、支配树、循环树、位置表和单条指令的创建等原语。
[分配回归测试](../regalloc_test.go) 用相同输入分别运行两种实现并比较完整分配指纹。
[活性](../goml_pass_regflow_test.go)、[栈槽](../goml_pass_regspill_test.go)和[边搬移](../goml_pass_regedge_test.go)
测试还检查中间状态。[整程序测试](../../test/testdata/gomlssa_execute.go) 让整数和浮点值跨调用存活，
在循环中交换多个值，并在 amd64 上额外覆盖死寄存器和死栈槽以检查结果。

## 编写类型化的优化 pass

[main.goml](main.goml) 负责组合阶段转换。驱动器和[优化器](optimize.goml) 都通过独立的
`gssa::ir` 包访问 SSA。只有该包内部可以直接读取底层图、访问原始操作数和构造值引用。
[value.goml](ir/value.goml) 定义了不同类型的值引用。按 ID 查找时，`lookup(f, index)`
返回 `Option[Value]`。例如，匹配到 `Integer(Int32(x))` 后，`x` 就是一个 `I32`。

下面的 GoML 函数尝试用 `src` 替换 `dst`。

```goml
use module::ir;

pub fn forward(f: ir::GenericFunction, dst: ir::I32, src: ir::I32) -> () {
    ir::replace(f, ir::IntPair::Pair32(dst, src))
}
```

`Pair32` 的两个参数都是 `I32`。传入 `I64`、`F32` 或 `Mem` 会在编译期报错。
`IntExpr::Binary` 和 `replace` 共用 `IntPair`，所以二元运算与替换都要求两个值同宽。
已知具体类型时可以直接构造 `Pair32`。从工作队列取出两个 `IntValue` 时，
`ir::pair(x, y)` 会匹配它们的位宽，位宽不同就返回 `None`。

整数优化器只扫描一次图来收集整数，8、16、32 和 64 位整数共用一个工作队列。
每个整数 Phi 都有固定的输入类型，例如 `Phi32` 的输入是 `Vec[(EdgeId, I32)]`。
优化器在传播结束后统一提交改写，避免在循环回边的信息到达前折叠 Phi。

### 哪些约束由类型系统保证

| 接口 | GoML 编译期保证 | 导入、查询或改写时检查 |
| --- | --- | --- |
| `lookup(f, index)` | 只接受 `GenericFunction`，通过枚举分支获取具体类型的值。 | ID 存在，值仍有效，可以识别其表示类型。 |
| [整数表达式](ir/integer.goml) | 二元运算接受同宽整数对。 | 原生操作码的宽度与结果及操作数的表示一致。 |
| `phi(f, value)` | 每个 `IntPhi` 分支的所有输入同宽。 | 结果与输入的位宽、前驱槽位、支配关系和未解析的输入。 |
| [Load 和 Store](ir/memory.goml) | 例如 `Write32` 接受 `Mem, Ptr32, I32, Mem`，`Read32` 接受 `I32, Ptr32, Mem`。 | 原生指针的元素类型、数据类型和 Store 的类型元数据一致。 |
| `replace(f, pair)` | 只接受通用 SSA 函数和同宽整数对，目标值在前。 | 所属函数、图版本号、精确的 Go 类型和支配关系。 |
| [物理位置查询](ir/locations.goml) | `location` 要求 `AllocatedFunction` 和 `AllocatedValue`，`final_location` 要求 `FinalFunction` 和 `FinalValue`。 | 寄存器编号范围、栈槽元数据和结果选择指令的寄存器分配。 |

当前的表示类型包括不同宽度的整数和浮点数、布尔值、标志位、内存状态和带元素类型的指针。
同宽的有符号整数、无符号整数和命名整数类型可以共享一个表示类型。例如，`int32` 和 `uint32`
都对应 `I32`。优化器只执行对这一类值都成立的算术变换。直接用另一个定义替换某个值时，
还要求两者的 Go 类型完全相同。

如果无法证明类型匹配，优化器会保留原指令。常见情况包括用整数或 `unsafe.Pointer` 表示的地址，
以及含有未解析输入的 Phi 节点。底层图保留所有原生指令，供校验和回写使用。

### 用刚写入的值消除一次读取

[测试程序](../../test/testdata/gomlssa.go) 中的 `readBack` 写入一个整数，随后从同一个地址读取。

```go
func readBack(p *int32, x int32) int32 {
    *p = x
    return *p
}
```

[simplify_load](optimize.goml) 调用 [stored_integer](ir/memory.goml) 检查地址和内存链。
这里可以直接返回 `x`，写入和空指针检查仍然执行。

### 额外优化

启用位 `1` 时，[整数重写](ir/rewrite_integer.goml)在早期拷贝消除之前把结果交给稀疏传播工作队列。
抵消、取反和掩码规则保持位宽及模运算语义。[范围分析](ir/bound_facts.goml)跟踪无符号区间和已知为零或一的位。
[边界证明](ir/bound_prove.goml)还利用支配当前块的比较条件，最多检查 32 个支配块，
每次局部查询最多推导 128 条事实。证明成功时把 `IsInBounds` 或 `IsSliceInBounds` 替换为真，
其余检查交给后续 pass。[边界用例](../../test/testdata/gomlssa_bounds/main.go)同时验证可消除的检查和必须保留的越界 panic。禁用早期拷贝消除也会跳过这些通用重写。

[内存转发](ir/memory.goml)对每个整数读取最多回溯 64 个内存操作。
每个地址另有 32 个节点的预算，用于追踪类型相符的拷贝、空指针检查和常量指针偏移。
可跨过同一基址上字节范围互不相交的写入。内存 Phi 的所有输入路径必须找到同一个可用定义。
到达初始内存时，还能复用前 64 个值 ID 中来自严格支配块的同地址读取。原有写入和空指针检查保留。
别名不明、部分重叠、调用、原子操作、内存回边或预算耗尽都会停止搜索。
[示例](../../test/testdata/gomlssa_memory/main.go)覆盖连续写入和分支合流。

[自动向量化](ir/pass_autovec.goml)在 `lower` 之前识别从零开始、步长为一、两次整数读取和一次写入的循环。
[AMD64 后端](../goml_pass_autovec.go)每轮处理 16 字节，使用 SSE2 执行整数异或、按位或、按位与、加法和减法。
`GOAMD64=v3` 及以上的按位与、加法和减法使用三操作数的 VEX 编码。长度、空指针或重叠检查不通过时执行原标量循环，
尾部不足一个向量的元素也由它处理。其他循环形态、目标平台、插桩、`-spectre=index` 和 `-N` 保留标量代码。

### 机器指令与验证

[MachineInstruction](ir/machine.goml)表示物理输入输出、寄存器搬移、溢出、重载、覆盖和 Wasm 栈操作。
`allocated_machine` 和 `final_machine` 要求函数和值属于相同阶段。导入时校验 ABI、固定寄存器、
结果与输入的约束、寄存器掩码和临时寄存器冲突。原有指令访问器仍提供操作码视图。

用 `gomlssa=64` 校验原生分配器，用 `80` 校验 GoML 分配器。
[独立校验器](../goml_validate.go)在分配前记录符号操作数，沿控制流和循环跟踪寄存器、栈槽的内容，
分配后逐条检查 Phi 的入边。[差分测试](../goml_validate_test.go)还在 `lower` 前每个启用的通用 pass
执行前后解释固定种子的测试程序。它覆盖有限输入和特定错误，不能证明任意程序的语义等价。

## 各阶段能看到哪些指令

[指令定义](ir/instructions.goml)把 12 个阶段划分为 5 组。每个函数按 SSA 值 ID 保存本阶段的指令表。
指令集合相同的阶段可以共用分析代码。它们各自的函数类型仍然限制阶段转换顺序。

| 函数阶段 | 指令类型 | 能表示的操作 |
| --- | --- | --- |
| `Generic` | `GenericInstruction` | 允许尚未按 ABI 展开的调用以及 `SelectNAddr`。 |
| `CallsExpanded`、`Expanded` | `ExpandedInstruction` | 上述操作已消除，仍可表示待展开的写屏障。 |
| `Barriered`、`Lowering` | `MixedInstruction` | 通用运算、虚拟拷贝、已选择的机器指令等可以共存。待展开的写屏障已消除。 |
| `Lowered` 到 `Flagged` | `LoweredInstruction` | 目标架构指令以及 `checkLower` 允许保留的 Phi、结果选择等结构性操作。 |
| `Allocated`、`Final` | `AllocatedInstruction` | 保留已降低指令，还能表示寄存器拷贝、溢出到栈、从栈重载和寄存器破坏。 |

例如，`OpCopy` 在通用 SSA 中是 `VirtualCopy`。从 `checkLower` 到寄存器分配前的指令集合没有这个分支。
寄存器分配引入的 `OpCopy` 则是 `RegisterCopy`。前端内建函数也可能直接生成目标架构指令，
因此早期阶段允许 `Selected`。原生图导入时仍要检查目标架构、`MakeResult` 的控制位置和 `GetG` 的寄存器条件。

### 遍历寄存器分配后的指令

[visit.goml](ir/visit.goml) 为每个阶段提供一个遍历函数。下面的代码按块布局和块内顺序，
收集每条 `Spill` 写入栈槽的源值 ID。一个值可能出现多次。

```goml
use module::ir;

pub fn spilled_values(f: ir::AllocatedFunction) -> Vec[isize] {
    let ids: Vec[isize] = Vec::new();
    ir::visit_allocated(f, |site, op| {
        if let ir::AllocatedInstruction::Spill = op {
            if let Some(id) = ir::operand(site, 0) {
                ids.push(id);
            }
        }
    });
    ids
}
```

`visit_scheduled` 的回调接收 `LoweredInstruction`，使用上面匹配 `Spill` 的回调会在编译期报错。
已知值 ID 时，可以直接调用 `allocated_instruction(f, id)`。空槽和越界 ID 返回 `None`。
`opcode_info(site)` 提供原生指令名、调用和副作用信息。`operand(site, slot)` 返回操作数的 SSA 值 ID。
遍历期间借用的操作数只能在原图版本内查询。

导入时，GoML 根据阶段构造指令表，并在回写前检查每条指令能否还原出原操作码。
[回写器](ir/to_ssa.goml) 使用该阶段的编码函数生成操作码。操作数、类型、源码位置和辅助数据仍由底层图保存。
目标架构操作和未单独建模的通用操作使用构造器私有的类型封装，调用方不能从任意整数构造它们。

## 各阶段的不变量

[model.goml](ir/model.goml) 为 12 个阶段分别定义了函数类型。[pipeline.goml](ir/pipeline.goml)
中的每个阶段转换都接收一个阶段的函数，返回下一阶段的函数。例如，`schedule` 返回
`ScheduledFunction`，而 `reg_alloc` 要求传入 `FlaggedFunction`。
如果跳过 `flag_alloc`，GoML 会在编译期拒绝这次调用。

Go 端提供按执行顺序排列的原生 pass 列表，负责启用和禁用 pass，并沿用现有的日志、计时、调试和校验机制。
每个 pass 都有一份契约，声明它依赖哪些条件、建立哪些保证，以及哪些保证会失效。
驱动器在阶段转换时检查这些条件，遇到没有契约的 pass 会报错。阶段边界导入的图还必须通过对应的校验。

| 函数类型 | 建立该阶段的步骤 | 关键不变量 |
| --- | --- | --- |
| `GenericFunction` | 构建 SSA | 块和值的 ID、双向边、Phi 槽位、使用计数、支配关系、内存操作数和操作码元数据合法。 |
| `CallsExpandedFunction` | `expand calls` | 需要按 ABI 展开的调用已处理完毕。 |
| `ExpandedFunction` | `decompose builtin` | 内置聚合类型的 Phi 已拆分。32 位目标上的宽整数 Phi 也已拆分。 |
| `BarrieredFunction` | `writebarrier` | 不再有待展开的 `StoreWB`、`MoveWB` 或 `ZeroWB`。 |
| `LoweringFunction` | `lower` | 目标架构指令可以与等待清理的通用操作共存。 |
| `LoweredFunction` | `checkLower` | 只保留目标架构操作和允许存在的结构性操作。 |
| `PreparedFunction` | `critical` | 控制流图中没有关键边。 |
| `LaidOutFunction` | `layout` | 除入口块外，每个块至少有一个前驱在布局中排在它之前。 |
| `ScheduledFunction` | `schedule` | Phi 位于块首，块内定义排在普通使用点之前。 |
| `FlaggedFunction` | `flagalloc` | 使用标志位时以及标志位仍活跃的块出口处，标志位必须可用。重新计算后可以保留原来的虚拟引用。 |
| `AllocatedFunction` | `regalloc` | 已检查物理位置和结果选择指令的输出。此时不再要求严格的 SSA 支配关系。 |
| `FinalFunction` | 所有已启用的 pass 执行完毕 | 物理位置仍然有效。可选的 `trim` 可能重新引入关键边。 |

阶段函数的类型签名约束执行顺序。依赖具体函数和目标架构的条件由运行时校验器检查。
Go 编译器持有可变的 SSA 图。每执行一个 pass 或成功提交一批改写，图版本号就会递增。
过期的引用不能用于推进阶段或提交改写。由于相邻阶段会复用向量的底层存储，跨阶段保留快照时需要单独分配存储空间。

## 图的表示、校验与回写

- [from_ssa.goml](ir/from_ssa.goml) 按稀疏 ID 导入块和值，单独记录块的布局顺序。
  每个 Phi 输入都关联到目标块的前驱槽位，因此起点和终点相同的多条边也能区分。
- [operation.goml](ir/operation.goml) 为整数运算、读写内存、静态调用和 Phi 等常用操作提供独立的枚举变体。
  其他指令保留操作码、完整参数、辅助数据和副作用信息。架构分类和块元数据来自
  [genops.go](genops.go) 和 Go 编译器的原生表。
- [graphcheck.goml](ir/graphcheck.goml) 和 [verify.goml](ir/verify.goml) 校验控制流、操作数、
  类型、调度顺序和阶段不变量。未使用的内存值、拷贝或孤立块可能让块出口处的内存状态暂时无法确定。
  此时仍执行局部检查，等清理完成后再校验完整的内存链。在 `checkLower` 之前，废弃的 `OpInvalid`
  可能仍被死代码引用，Go 端会用 SSA 活跃性分析检查这些引用。
- [locations.goml](ir/locations.goml) 区分寄存器、栈槽、二元组输出、多返回值列表和没有物理位置的值。
  如果结果选择指令的结果位于寄存器中，该寄存器必须与生产指令对应的输出寄存器一致。
- [to_ssa.goml](ir/to_ssa.goml) 将校验过的图写回原函数。复用原有块和值对象，可以让命名值、
  缓存和辅助表中的引用继续有效。类型、符号、源码位置、ABI 数据和物理位置也保留原有的 Go 对象身份。
  快照仅在当前编译器调用期间有效。
- [optimize.goml](optimize.goml) 用工作队列传播整数信息，处理拷贝链、Phi 输入和循环回边。
  [goml_write.go](../goml_write.go) 在修改图之前校验整批改写，再调用原生的重置和拷贝操作维护使用计数和缓存。
  该批量改写接口支持整数常量和拷贝。控制流图改写与指令选择使用 pass 内的可变视图。

## 在优化前后执行同一张图

[GoML 解释器](ir/interpreter.goml) 从原生函数导入并校验通用 SSA。它以实际前驱边选择 Phi，
在进入基本块时同时更新所有 Phi，并按数据依赖执行未调度的指令。嵌套调用共用 128 次基本块的默认执行预算。
[测试驱动](../goml_interpreter_test.go) 比较返回值、逐字节内存和停止原因，包括 panic 之前的写入。
未绑定的调用、不支持的指令、无法解开的依赖环和超出预算都会使差分测试失败。
[解释器生成代码](../goml_generated_test.go) 仅参与测试构建。

[覆盖测试](../goml_interpreter_coverage_test.go) 按实际执行记录逐项核对当前编译器的 opcode 表。
当前版本执行了 1,773 条通用指令、9 条前端提前选择的 AMD64 指令和全部 8 种通用基本块。
通用表中另有 6 项。构图时使用的 `FwdRef`、`Unknown` 没有可观察的运行值。
`StoreReg`、`LoadReg`、`ClobberReg`、`Clobber` 由寄存器分配或活跃性分析引入，交给原生后端执行。

| 语义 | 实现与边界 |
| --- | --- |
| [整数和浮点](ir/interpreter_scalar.goml) | 整数按位宽截断，浮点以 IEEE 位模式传递。浮点转整数超出表示范围时采用执行测试的 Go 主机语义。 |
| [复合值和调用](ir/interpreter_values.goml) | 元组和聚合值使用不可变的字段列表。调用通过[测试环境](../goml_interpreter_env_test.go)按符号或代码地址绑定到另一个 SSA 函数或 Go 函数。运行时寄存器、符号地址、栈上返回地址及恢复分支由环境提供。 |
| [内存](ir/interpreter_memory.goml) | 字节地址从 1 开始，0 表示 nil。按目标字节序读写，每次写入生成新内存版本。原子操作按单线程顺序执行，屏障不模拟 GC 或并发调度。 |
| [SIMD](../goml_interpreter_simd_test.go) | GoML 负责类型和操作数传递，Go 测试代码按向量元素执行 1,368 条操作。硬件对照允许估算倒数和估算平方根倒数的指令误差，并按浮点值比较 NaN。 |

[差分测试](../goml_differential_test.go) 使用 48 个固定种子，每个种子生成三张图，共 144 张图、1,056 组输入。
循环图覆盖平行边、同时交换的 Phi 和跨迭代内存。分支图覆盖指针别名、部分重叠和写入后 panic。
混合图把 SIMD、浮点转换、原子写入、数组和调用串在一起。每张图先对照独立的 Go 计算结果，
再执行一次真实的 `gomlOptimize`，重新导入函数并核对所有输入。另有逐指令测试和故意改错结果的反例。

在源码树根目录运行覆盖检查、复现单个种子或进行 fuzz 测试。新发现的失败输入可用 Go 输出的
`-run=FuzzGoMLDifferential/...` 命令复现。

```sh
./bin/go test -count=1 -run '^TestGoML(Interpreter|Vector|Differential)' cmd/compile/internal/ssa
./bin/go test -count=1 -run '^TestGoMLDifferential$/^seed17$' cmd/compile/internal/ssa
./bin/go test -run '^$' -fuzz '^FuzzGoMLDifferential$' -fuzztime=30s -parallel=4 cmd/compile/internal/ssa
```

## 通过真实后端执行整程序

[ssadiff](ssadiff/main.go) 默认用同一工具链构建三次，均启用 `-c=1` 和 `ssa/check/on`。

1. `gomlssa=32` 记录原生基准。
2. `gomlssa=54` 运行 GoML pass，逐次校验、回写，并与基准比较每个函数的每个 pass。首个不同的记录包含包名、函数名、pass 和两侧的摘要。
3. `gomlssa=23` 开启额外优化，允许中间图发生变化，比较程序行为。

[指纹](../goml_trace.go) 保留块和值的顺序、边槽号、操作码、类型、辅助信息、使用计数、源码位置、
命名值及物理位置。[集成测试](../../test/gomlssa_pass_test.go) 使用 `go tool compile` 直接对比指纹和目标文件字节，
覆盖默认模式、`-N`、单独禁用优化和 Typed IR 前端。用 `-passes=false` 可切换到原来的 `0/6/7` 往返验证。
同一发布版本的编译器重新安装后，`go build` 可能复用上次结果。需要强制重编时可设置 `GOFLAGS=-a`。

三次执行都必须成功，标准输出和标准错误分别逐字节比较。选择输出稳定、可重复执行的程序。
文件、网络等外部副作用也会发生三次。若要对比 panic，请在程序内恢复并输出稳定的结果。

```sh
./bin/go install cmd/compile
./bin/go build -o /tmp/ssadiff cmd/compile/internal/ssa/_goml/ssadiff
/tmp/ssadiff src/cmd/compile/internal/test/testdata/gomlssa_execute.go
./bin/go test -count=1 -run '^TestGoMLSSAExecution$' cmd/compile/internal/test
```

也可以在其他 Go 项目中运行 `/tmp/ssadiff -stdin input.txt ./cmd/example arg1`。
默认只对主包启用编译参数。用 `-pattern 'example.com/project/...'` 指定包范围。
用 `-clobber` 在三次构建中覆写死寄存器与已失效的栈槽。
用 `-target linux/arm64` 选择其他平台，`-runner` 可以指定运行器路径。

`GOMLSSA_CROSS=1` 为 `TestGoMLSSAPasses` 和 `TestGoMLSSAExecution` 选择 13 个 Linux 架构和 `js/wasm`。
前者比较指纹和目标文件字节，无需运行目标程序。基线比较 32 与 54，额外优化用例比较 33 与 119，
双方启用相同优化，GoML 一侧额外校验寄存器分配。交叉编译时，[隔离测试](../../test/gomlssa_rewrite_test.go)
用临时 overlay 将全部原生匹配器替换成一经调用即报错的函数，并要求一次原生对照编译触发错误。
矩阵中所有 GoML 编译都使用这份隔离编译器。只有执行测试需要 PATH 中的 Linux QEMU 用户态运行器及 Node.js。
[硬件对照](../goml_interpreter_hardware_amd64_test.go) 在具备所需 AVX-512 等扩展的 AMD64 机器上，
通过临时 Go overlay 调用 `archsimd`，不支持的主机会跳过此项。

```sh
GOMLSSA_CROSS=1 ./bin/go test -count=1 -v -run '^TestGoMLSSAExecution$' cmd/compile/internal/test
GOMLSSA_SIMD=1 ./bin/go test -count=1 -v -run '^TestGoMLVectorHardware$' cmd/compile/internal/ssa
```

## 重新生成与测试

先构建当前 Go 源码树，并确保 PATH 中有 Go 1.26 和 GoML 0.1.69。
[构建脚本](../../../build.goml)调用当前源码树的 Go 工具。在 `src/cmd/compile` 中运行 `goml build --list` 查看任务。
`goml build` 默认检查格式、生成的规则和两组绑定。`goml build generate` 先生成规则函数，再生成绑定与同包 Go 文件。
`goml build test` 重建编译器并运行本机测试。`goml build cross` 运行交叉编译对照，
`goml build ci` 合并上述两组测试，`goml build execute` 运行目标程序。

`goml build bench` 在 Linux 和 macOS 上直接调用单工作线程编译器，关闭内联，
统计耗时、峰值常驻内存和代码段符号总字节数。单独的 Go 基准关闭内联，使用一个 CPU，
比较 `typedir=0,gomlssa=0` 与 `typedir=1,gomlssa=17` 的运行时间、分配字节和次数。
应在相同 CPU 和目标指令级别下比较。每百次发布一次的基准以一整批为单位。

使用当前源码树中的 Go 工具链和支持同包导出与生成绑定的 GoML 工具链。[genops.go](genops.go)
读取 [opGen.go](../opGen.go) 和各架构的定义，生成 GoML 所需的操作码和块元数据。
随后，`goml bind-go` 更新 [bindings_generated.goml](ir/bindings_generated.goml) 中的声明，
`goml export-go` 生成宿主包代码。需要更多 Go API 时，修改[绑定清单](goml.toml)。
修改 `_gen` 下的规则或操作码表后，运行不带筛选条件的 `go generate cmd/compile/internal/ssa`，
确保 Go 在生成 GoML 绑定之前更新 `opGen.go` 和两套规则输出。
[main.goml](main.goml) 中的生产入口使用 `go_local`。解释器和 pass 覆盖率检查使用
`go_local_test`，仅将其私有依赖写入 `goml_generated_test.go`。
重新生成时应保留两个输出文件及其归属清单。

```sh
export GOROOT="$PWD" GOTOOLCHAIN=local
export PATH="$GOROOT/bin:$HOME/.goml/bin:$PATH"
go generate cmd/compile/internal/ssa
goml bind-go --project src/cmd/compile/internal/ssa/_goml --in-package --check
(cd src/cmd/compile/internal/ssa/_goml && goml check --verify-go)
go install cmd/compile
go test -count=1 -run '^TestGoML' cmd/compile/internal/ssa cmd/compile/internal/test
go test cmd/compile/internal/ssa/_goml/ssadiff
```

添加 pass 时，在 [ir/pipeline.goml](ir/pipeline.goml) 中声明它的契约，并在 [passes.goml](ir/passes.goml) 注册实现。如果它建立了新的阶段边界，
还需要增加阶段类型、转换函数和校验逻辑。可选 pass 可能被跳过，因此必经的阶段边界应由必需的 pass 建立。

当 `PATH` 中可以找到 `goml` 时，[TestGoMLTypeErrors](../goml_value_test.go) 会分别编译正确和错误的
GoML 示例，验证 IR 包的类型约束和可见性。[集成测试](../../test/gomlssa_test.go) 会逐字节比较回写前后的目标文件，
检查启用和禁用优化时的阶段顺序，并验证读写优化的结果。
