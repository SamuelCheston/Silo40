defineEvent({
  id: "receiver_backs_off",
  title: "把手缩了回去",
  description: "接收者已经看到了材料，也承认它可能是真的。可那天之后，他没有留下副本，也没有再提核对的事。再问起时，他说最近手头的事太多，等一等。材料回到了你手里，比递出去时旧了一点。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // 20 分册 §4.5：first_receiver_verifies 的改写变体。覆盖部门对泄漏事实
  // 已有确信 (B≥0.45) 但正处在 T1-3 关系冷却时——接收者不再留下旁证。
  // 两节点互斥：正常版要求至少一个达标部门不在冷却，本变体要求达标部门
  // 全部在冷却。确定性分支，无随机源。
  trigger: all(
    eventTriggered("player_action", "action_share_info"),
    timestampAtOrAfter(124, 1) // 与 first_receiver_verifies 同窗口, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var profs = ctx.professions || [];
      var cm = ctx.countermeasure || {};
      var rel = cm.relation_cooldown || {};
      var watch = cm.contact_watch || {};
      var active = false;
      for (var dept in rel) {
        if (rel[dept] > 0) {
          active = true;
          break;
        }
      }
      for (var dept in watch) {
        active = true;
        break;
      }
      if (!active) {
        return false;
      }
      for (var i = 0; i < profs.length; i++) {
        var bs = profs[i].beliefs || [];
        for (var j = 0; j < bs.length; j++) {
          if (bs[j].b >= 0.45) {
            return true;
          }
        }
      }
      return false;
    },
    apply: function(ctx) {
      return {
        effects: [
          professionMetricDeltaAll("panic_value", 0.01), // initial calibration, TODO(balance)
          siloMetricDelta("dept_tension", 0.01),         // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
