package engine

// 22 黑箱学习系列 01 卷 §9 参数总表：世界侧数值集中定义于此。
// 所有数值为推荐初值，等待 sim 校准覆盖 (TODO(balance))。
// 叙事与 UI 不得写死时间描述 (00 卷 §10 纪律)。
//
// 属格划分 (00 卷 §5.2 真值/信念隔离)：
//   - 世界侧物理参数 (真值)：Θ 动力学、E(r,Θ) 曲线、服从脉冲与观测信号
//     特性——黑箱回合 (信念与决策) 禁止引用 (01 卷 §5.5 禁止读心审计)。
//   - 1 号内部参数 (信念/决策)：先验、内部似然、漂移上界假设、伪装率
//     假设形式、决策菜单、压力代价、冷却与日志容量——集中在
//     service/silo1_blackbox_constants.go (黑箱壁禁止决策侧 import engine)，
//     与本表保持独立同值基线 (01 卷 §6.2)。

// —— 世界侧：Θ 动力学 (01 卷 §3.2 候选 A 分段线性加性) ——

const (
	// BlackBoxRCalm r_calm：正常带上界。r ≤ r_calm 时 growth = 0、全速衰减。
	// TODO(balance)
	BlackBoxRCalm = 0.35
	// BlackBoxRFull r_full：增长饱和点。0.85–1.0 留为纯危险余量 (DEATH 线 1.0
	// 之下)。TODO(balance)
	BlackBoxRFull = 0.85
	// BlackBoxGrowthMax g_max：最大月增长率。反应快 (00 卷 §3 定稿、裁决 13)：
	// 满压 1–2 月明显抬头，5 月到危险区，约 6 月进叫板档、8–9 月到 Θ=1。
	// TODO(balance)
	BlackBoxGrowthMax = 0.12
	// BlackBoxTauDecay τ_decay：衰减时间常数 (月)。裁决 12–18 月量级；一年安抚
	// 0.60 → ≈0.27；建立快消解慢 = 1:3 (00 卷 §3 定稿)。TODO(balance)
	BlackBoxTauDecay = 15.0
)

// —— 世界侧：执行强度单峰 E(r, Θ) (01 卷 §4 候选 A 高斯型) ——

const (
	// BlackBoxPeakR0 r_0：Θ=0 时峰位。略高于 r_calm：例行压力稍带紧迫感时
	// 执行最卖力。TODO(balance)
	BlackBoxPeakR0 = 0.45
	// BlackBoxPeakShiftK k_shift：峰移斜率 (单调左移)。Θ=1 时峰位 0.15：只剩
	// 温和指派还能命中甜蜜点。TODO(balance)
	BlackBoxPeakShiftK = 0.30
	// BlackBoxPeakE0 e_0：Θ=0 时峰高。最忠诚 95%。TODO(balance)
	BlackBoxPeakE0 = 0.95
	// BlackBoxPeakE1 e_1：Θ=1 时峰高。彻底离心也有 40% 表面功夫 (阳奉阴违封顶
	// 出力)。TODO(balance)
	BlackBoxPeakE1 = 0.40
	// BlackBoxPeakSigma0 σ_0：Θ=0 时峰宽。顺从期容错窗口约 ±0.2。TODO(balance)
	BlackBoxPeakSigma0 = 0.20
	// BlackBoxPeakWidthK k_width：峰宽收窄斜率 (单调收窄)。Θ=1 时宽 0.10：
	// 容错减半。TODO(balance)
	BlackBoxPeakWidthK = 0.50
)

// —— 世界侧：G10 表面服从脉冲 (22-02 §3.5 ΔE_show、02 卷 §6 缺口清单) ——

const (
	// BlackBoxObediencePulseDeltaE ΔE_show：通牒后 E 的一次性脉冲幅值 (持续
	// 1–2 月，随脉冲剩余月递减)，使通牒刚结束时的执行观测量系统性偏乐观。
	// TODO(balance)
	BlackBoxObediencePulseDeltaE = 0.25
	// BlackBoxObediencePulseMonths 通牒签发时置入 ObediencePulse 的初始月数
	// (22-02 §3.5「持续 1–2 月」)。TODO(balance)
	BlackBoxObediencePulseMonths = 2
)

// —— 共享阈值：Θ 语义档 (01 卷 §1) ——

const (
	// BlackBoxThetaDanger θ_danger：危险区阈值。越过之后人人自危，公开叫板成为
	// 可能；与 N=20 箱边界 (12/20) 对齐。TODO(balance)
	BlackBoxThetaDanger = 0.60
	// BlackBoxThetaDefy θ_defy：叫板阈值。03 卷 §2.1 B4 抗命档下界；满压约
	// 6 月到达。TODO(balance)
	BlackBoxThetaDefy = 0.70
)

// —— 1 号内部：信念先验/漂移与伪装假设/月度决策 (01 卷 §5.1/§5.3/§5.4/§6) ——
// 集中在 service/silo1_blackbox_constants.go (黑箱壁禁止决策侧 import engine)。

// —— 观测信号特性 (01 卷 §5.2；信号类型键见 model.BlackBoxSignal*) ——

const (
	// BlackBoxDelayReceiptDelay δ：回执/执行回报时延 (月)。TODO(balance)
	BlackBoxDelayReceiptDelay = 1
	// BlackBoxDelayExecutionGap δ：复核差异 (月)。TODO(balance)
	BlackBoxDelayExecutionGap = 2
	// BlackBoxDelayLineTone δ：例行汇报态度 (月)。与 SILO1_DECEIVE
	// DelayMonths=2 同量级。TODO(balance)
	BlackBoxDelayLineTone = 2
)

const (
	// BlackBoxNoiseReceiptDelay σ：回执最硬。TODO(balance)
	BlackBoxNoiseReceiptDelay = 0.10
	// BlackBoxNoiseExecutionGap σ：复核差异。TODO(balance)
	BlackBoxNoiseExecutionGap = 0.12
	// BlackBoxNoiseLineTone σ：态度最软。TODO(balance)
	BlackBoxNoiseLineTone = 0.15
)

const (
	// BlackBoxDisguiseOffsetReceiptDelay d：回执偏移。TODO(balance)
	BlackBoxDisguiseOffsetReceiptDelay = 0.05
	// BlackBoxDisguiseOffsetExecutionGap d：复核偏移。TODO(balance)
	BlackBoxDisguiseOffsetExecutionGap = 0.15
	// BlackBoxDisguiseOffsetLineTone d：越主观的信号越容易被粉饰。TODO(balance)
	BlackBoxDisguiseOffsetLineTone = 0.25
)

// —— 世界侧：伪装概率形式 p_disg(Θ) = clamp01((Θ − onset)/span) (01 卷 §5.2) ——

const (
	// BlackBoxDisguiseOnset 伪装启动点：戒心过半才开始系统性粉饰太平。
	// TODO(balance)
	BlackBoxDisguiseOnset = 0.30
	// BlackBoxDisguiseSpan 伪装爬升跨度。TODO(balance)
	BlackBoxDisguiseSpan = 0.40
)

// —— 世界侧：伪装力度漂移 P_s(t) (05 卷 §4.1/§4.4) ——
//
// 本地 IT 的粉饰力度不是 Θ 的函数，而是带惯性的有界随机游走；产生侧用它
// 抬高或压低伪装频率 (p_disg·P)。1 号内部只握有基线，不估计 P、模型里也没有
// 这一项——这是「内部假设 ≠ 世界真值」的结构性缺口与估计地板的来源。P 跨越
// 1：1 号有时低估、有时高估，方向本身不可学习。数值均为推荐初值
// (TODO(balance))。
const (
	// BlackBoxDisguiseTempoLo/Hi 伪装力度游走边界。关于 1 对称：区间不对称会让
	// 平稳均值偏离 1，重新产生可学的固定方向 (05 §5.5)。TODO(balance)
	BlackBoxDisguiseTempoLo = 0.70
	BlackBoxDisguiseTempoHi = 1.30
	// BlackBoxDisguiseTempoCenter 弱均值回归目标 = 1：平稳分布以基线为中心，
	// 长期不存在可利用的平均方向 (05 §5.5)。若设成 ≠1，均值会给出固定符号的
	// 系统偏差，玩家可用长期平均把它学走。TODO(balance)
	BlackBoxDisguiseTempoCenter = 1.00
	// BlackBoxDisguiseTempoInitHalf 首次落数的对称半幅：初值取 [1−Half, 1+Half]。
	// 必须对称，否则一局前段的初值瞬态会形成固定方向 (即使回归中心为 1)。
	// 取 0.25 = 0.5×边界半幅：初始姿态决定整局偏移，每局随机、跨局对称。
	// TODO(balance)
	BlackBoxDisguiseTempoInitHalf = 0.25
	// BlackBoxDisguiseTempoStep 月度随机游走步长半宽 (均匀)。
	BlackBoxDisguiseTempoStep = 0.05
	// BlackBoxDisguiseTempoKappa 向中心回归的拉力 = 0：纯有界随机游走。均值
	// 回归会把潜变量尽快拉回中心，样本一长就被平均掉、地板随之消失 (A8 实测
	// late < mid)。不回归时混合时间 ≈ (区间/步长)² 月，远大于单局长度，单局内
	// 不会收敛到真值；又因区间与初值都对称，跨局无固定方向。TODO(balance)
	BlackBoxDisguiseTempoKappa = 0.0
)

// 02 §5.3 的「合规剪影」不再做成**所有信号共有**的平移：共享项是可被跨信号
// 差分/均值约掉的公共未知量，等于给反解留接口。这里改为 §4.4 的每信号独立
// 口径偏置 c_k——每个部门有自己的粉饰口径，方向与幅度互不相关。

// —— 世界侧：每信号独立姿态 ρ_k(t) 与口径偏置 c_k(t) (05 卷 §4.4) ——
//
// 共享 P 只能解释「同期三信号共同偏移」这一部分；一旦三信号共享同一个
// 未知量，跨信号差分就能把它约掉，进而反解 Θ 与 P——设计上必须堵死。
// 因此每个信号再各持两个**独立**隐藏自由度：
//   - ρ_k：该类报告本月的粉饰姿态 (同时乘在伪装频率与单次偏移上)，围绕 1 的
//     有界游走；
//   - c_k：该类报告本月的口径偏置 (直接加在读数上，可正可负)，围绕 0 的
//     有界游走。
//
// 每信号各有自己的未知量，故单月 3 条观测对 1 个 Θ + 1 个 P + 3 个 ρ + 3 个
// c 是欠定的，没有可解的闭式反推；三者的中心都在基线 (1/0) 上，长期不会
// 留下固定符号的系统偏差。σ_k 完全不动。数值均为推荐初值 (TODO(balance))。
const (
	// BlackBoxDisguisePostureLo/Hi 姿态下/上界 (对称于 1，保证无平均方向)：
	// 姿态强弱 ±30%，作用在伪装频率**和**单次偏移量上——署名科室这几个月
	// 是敷衍应付还是认真粉饰，频率和力度会一起变。TODO(balance)
	BlackBoxDisguisePostureLo = 0.70
	BlackBoxDisguisePostureHi = 1.30
	// BlackBoxDisguisePostureStep 姿态月度游走步长半宽 (均匀)。
	BlackBoxDisguisePostureStep = 0.05
	// BlackBoxDisguisePostureKappa 姿态回归拉力 = 0 (同 TempoKappa：慢混合)。
	BlackBoxDisguisePostureKappa = 0.0
	// BlackBoxReportStyleHalf 口径偏置 c_k 的对称半幅 (读数层面 ±0.08)。
	BlackBoxReportStyleHalf = 0.08
	// BlackBoxReportStyleStep 口径偏置月度游走步长半宽 (均匀)。
	BlackBoxReportStyleStep = 0.02
	// BlackBoxReportStyleKappa 口径偏置回归拉力 = 0 (同 TempoKappa：慢混合)。
	BlackBoxReportStyleKappa = 0.0
)
