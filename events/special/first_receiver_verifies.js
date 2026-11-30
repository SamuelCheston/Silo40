defineEvent({
  id: "first_receiver_verifies",
  title: "接收者核验",
  description: "材料流出去之后，第一次有了不靠你的回音。某个部门的接收者没有照单全收——他们拿自己的旧记录对了一遍，指出一处对不上的地方，又补上一条你手里没有的旁证，把副本留在了本地。从这一刻起，这条链不再只由你一个人推着走。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // I-3 首选版（23-information-nodes §1、24-spec §1、12-chain-information §节点表）：
  // 首次分享后，接收部门信念层越过核验阈值时自发核验。部门信念层现已可读
  // （ctx.professions[].beliefs），故按设计实装首选版而非回退动作版
  // （receiver_verify_accompany 是玩家陪同核验、登记 fact:receiver_verification；
  // 本节点是接收者自发，不写公开证据登记簿，两者不重复）。
  // 后果按设计表：professionFragmentAdd —— 接收者留下第一份本地旁证。
  // 碎片显式取信息线复制事实 fact:info_chain_replication，部门留空由引擎取
  // 副本最少者：确定性落点、不消耗 gameplay RNG（knowledge/08 §1 情报观察不
  // 消耗 RNG、§7 不随意改变 RNG 调用次数）。空参随机抽碎片会移动全局 RNG
  // 序列、打乱同种子基线，故不用。
  trigger: all(
    eventTriggered("player_action", "action_share_info")
  ),
  script: {
    canTrigger: function(ctx) {
      // 核验阈值取深填目标 0.45（26-information-route-redesign §2），
      // initial calibration, TODO(balance)。泄漏事实已在快照层过滤。
      // 20 分册 §4.5：点火由复制心跳累计次数决定，不按日历；本地只要有
      // 联系人被调离或关系在冷却，接收者就不再留下旁证，由变体接管。
      var rep = ctx.states["special:replication_progress"];
      if (!(rep && rep.trigger_count >= 10)) { // initial calibration, TODO(balance)
        return false;
      }
      var profs = ctx.professions || [];
      var cm = ctx.countermeasure || {};
      var rel = cm.relation_cooldown || {};
      var watch = cm.contact_watch || {};
      for (var dept in rel) {
        if (rel[dept] > 0) {
          return false;
        }
      }
      for (var dept in watch) {
        if (watch[dept] > 0) {
          return false;
        }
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
          // 部门留空＝引擎取副本最少部门（确定性循环）；碎片显式给定，不抽 RNG。
          professionFragmentAdd("", "fact:info_chain_replication"),
          siloMetricDelta("history_burden", 0.01), // initial calibration, TODO(balance)
        ],
      };
    },
  },
});
