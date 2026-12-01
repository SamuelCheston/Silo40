defineEvent({
  id: "info_fact_fading",
  title: "淡忘预警",
  description: "曾经传开的那件事，正在某些部门里慢慢变淡。不是有人辟谣——是没人再提起，副本蒙了灰，当初信过的人开始记不清自己到底信过什么。走廊里偶尔有人问『那件事后来怎样了』，问完也就忘了。再没有人喂它，它很快就会淡到没人愿意再复述。",
  type: "INTERNAL",
  fire_mode: "REPEATABLE",
  cooldown_months: 9, // initial calibration, TODO(balance)
  // L-3 预警面（24-spec §1 L-3、23-information-nodes §3）。淡忘本体已在引擎
  // 运行（ApplyBeliefForgetting，0.005/月），部门信念层可读，故本节点读真实
  // 衰减态：某部门一条已成熟（matured，曾连续 18 月 B≥0.30）的事实，B 已跌到
  // 分享地板附近却尚未归零——这正是「快要没人愿意再复述」的可读信号。
  //
  // 预警阈值取 0.35 而不是绝对地板 0.30 (TODO(balance))：0.005/月的校准淡忘下，
  // 一条在中期成熟的事实要再过约 30 月才跌破 0.30；固定种子账本里 pact-open
  // 最早越 0.30 在 88 月，刚好晚于 25–85 观测窗，导致真实淡忘已经发生却报不出
  // 预警。0.35 仍高于实际分享地板 0.30，表示「接近无法复述」，不是把门槛改成
  // 永远可触发；越过绝对地板仍是同一条事实的更深一档，节点 9 月冷却会再次预警。
  // 注意：L-3 的「节点熄灭／完成键回退」语义仍未实装（不新增机制），本事件
  // 只做预警面，不回退任何完成键。
  //
  // 前置门槛是「玩家至少分享过一次」而不是 `public_fact_cross_dept`：后者
  // 需要 ≥3 条公开证据，把淡忘预警的观察面绑在公开发布量上。实测固定种子账本
  // 里，真正的「成熟后跌破地板」发生在玩家早期分享过、随后不再喂的部门
  // （pact-open 的 IT、rebellion/covert 的 Mayor），这些局未必有 3 条公开证据，
  // 旧的公开事实门因此把已经发生的淡忘整段挡在窗口外（0/12）。分享一次即可
  // 保证事实先在部门层站住、再自行淡忘，是淡忘预警的最小真实前置。
  trigger: all(
    eventTriggered("player_action", "action_share_info"),
    timestampAtOrAfter(125, 1) // 相对 Y3 起，initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var profs = ctx.professions || [];
      for (var i = 0; i < profs.length; i++) {
        var bs = profs[i].beliefs || [];
        for (var j = 0; j < bs.length; j++) {
          // matured 保证它曾越过地板；0 < b < 0.35 保证它已淡到接近分享
          // 地板而非从未达标 (TODO(balance))。
          if (bs[j].matured && bs[j].b > 0 && bs[j].b < 0.35) {
            return true;
          }
        }
      }
      return false;
    },
    apply: function(ctx) {
      return {
        effects: [
          // 记忆变淡带来的不安与口径分歧（微幅负向，非助力），
          // initial calibration, TODO(balance)。
          professionMetricDeltaAll("panic_value", 0.01),
          siloMetricDelta("dept_tension", 0.01),
        ],
      };
    },
  },
});
