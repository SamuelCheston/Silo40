defineEvent({
  id: "retelling_distortion",
  title: "走样的转述",
  description: "材料传过几手之后，一个走了样的版本流了回来。数字被记岔了，一段话被安到了别人头上，两个部门为『原文到底怎么写的』争执不下，而谁手里都没有原件。你认得那件事的骨架，却几乎认不出它的脸——转述每经一手就掉一层，掉下来的那些，正在变成新的传闻。",
  type: "SOCIAL",
  fire_mode: "ONCE",
  // R-1 转述衰减障碍（23-information-nodes §4 障碍表：转述衰减 0.25，走样版本
  // 回流）。复制心跳达到活链门槛（replication_progress 计数≥4，与 L-2 同口径）
  // 后，低叛乱路线上的一次性摩擦：走样版本引发口径之争。不新增机制，只读
  // 既有计数与叛乱上限。
  trigger: all(
    timestampAtOrAfter(125, 1), // 相对 Y3 起，initial calibration, TODO(balance)
    siloMetricLte("rebellion", 0.5) // 低叛乱路线专属窗口，initial calibration, TODO(balance)
  ),
  script: {
    canTrigger: function(ctx) {
      var st = ctx.states["special:replication_progress"];
      return !!(st && st.trigger_count >= 4); // 与 living_chain_confirmed 同门槛
    },
    apply: function(ctx) {
      return {
        effects: [
          // 走样版本引发不安与部门口径分歧（负向摩擦），
          // initial calibration, TODO(balance)。
          professionMetricDeltaAll("panic_value", 0.02),
          siloMetricDelta("dept_tension", 0.02),
        ],
      };
    },
  },
});
