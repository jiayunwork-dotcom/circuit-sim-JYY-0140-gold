# circuit-sim

circuit-sim 是一个修正节点法（MNA）电路仿真工具：输入包含 R / C / L / 独立电压源 V / 独立电流源 I / 二极管 D 的网表，先做直流工作点分析（各节点对地电压、各电压源支路电流），再做瞬态分析（沿时间轴输出各节点电压波形）。瞬态步进使用后向欧拉（Backward Euler）单步方法，全仓统一使用这一种离散化。

## 输入与边界

- 网表可以是 JSON（`{"ground":"0","elements":[...]}`）或一行一个元件的文本（`R1 n1 0 1000`，可选 `ic=.. il0=.. is=.. vt=..` 参数）。
- 接地参考节点约定为 `0` 或 `gnd`，每个网表必须且只能有一个参考节点。
- 直流工作点中电容开路、电感短路；电容初值来自 `ic`（默认 0），电感初值来自 `il0`（默认 0），直流与瞬态共用同一套初值约定。
- 解析与求解会拒绝：未知元件类型、缺节点、缺接地、零电阻 / 零电容 / 零电感、重复元件名、电压源（或直流短路的电感）形成的无阻环、不与地连通的悬浮节点、MNA 矩阵奇异、Newton 迭代不收敛。
- 瞬态参数：`dt` 必须为正，`tstop` 不得小于 `dt`，步数上限 20000；瞬态中 Newton 步内不收敛会自动减半步长重试，最多回退 8 次。

## 构建与运行

```bash
go build ./...
go run . -http :8080          # Web UI + API，浏览器打开 http://localhost:8080
go run . dc example/dc_divider.json
go run . tran example/rc.json -dt 0.001 -tstop 1.5
```

Docker：

```bash
docker build -t circuit-sim:probe -f benzhi.Dockerfile .
docker run --rm circuit-sim:probe go test ./...
```

## API

- `POST /api/dc`：body 为网表（JSON 或文本）→ `{"NodeVoltages":{"n1":..},"SourceCurrents":{"V1":..},"Iterations":n}`
- `POST /api/tran`：body 为 `{"netlist":<网表>,"dt":..,"tstop":..}`（netlist 可为对象或文本字符串）→ `{"T":[...],"Nodes":["n2"],"Values":[[...]]}`

失败时返回非 2xx 状态码与机器可读错误：`{"code":"singular_matrix","message":"..."}`。常见 code：`unknown_element_kind`、`missing_ground`、`zero_value`、`duplicate_name`、`voltage_loop`、`floating_node`、`no_convergence`、`bad_syntax`。

## 算例

- `example/dc_divider.json`：10 V 电源串 5k + 5k 分压，中点应为 5 V。
- `example/rc.json`：1k 串 100 µF，时间常数 0.1 s，充电末态逼近 5 V。
- `example/diode.json`：1k 限流二极管的直流钳位约 0.6 V。

## 包结构

- `internal/netlist`：解析（JSON / 文本）与校验（节点编号、接地、连通性、电压源环）。
- `internal/mna`：矩阵与 LU 分解、直流 MNA 组装、二极管 Newton 迭代、瞬态伴随模型。
- `internal/transient`：步进主循环、初值、参数上限、步长回退。
- `internal/api`：HTTP 服务与错误 JSON。
