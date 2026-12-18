<script setup lang="ts">
/** Edges of the decorative search tree, as [from, to] node indexes. */
const edges: readonly [number, number][] = [
  [0, 1], [0, 2], [1, 3], [1, 4], [2, 5], [2, 6], [4, 7], [5, 8],
]

/** Node positions in the 320x240 illustration viewBox. */
const nodes: readonly { x: number; y: number }[] = [
  { x: 160, y: 34 },
  { x: 92, y: 98 }, { x: 228, y: 98 },
  { x: 50, y: 164 }, { x: 126, y: 164 }, { x: 196, y: 164 }, { x: 270, y: 164 },
  { x: 146, y: 222 }, { x: 176, y: 222 },
]

/** Node indexes on the highlighted root-to-target path. */
const path = [0, 1, 4, 7]
const pathPoints = path.map((i) => `${nodes[i]!.x},${nodes[i]!.y}`).join(' ')
</script>

<template>
  <aside class="brand">
    <div class="brand__logo">
      <span class="brand__mark" aria-hidden="true">
        <svg viewBox="0 0 24 24" width="20" height="20" fill="none">
          <path d="M8 6 3 12l5 6M16 6l5 6-5 6" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" />
          <circle cx="12" cy="12" r="1.8" fill="currentColor" />
        </svg>
      </span>
      <span class="brand__name">Acking</span>
    </div>

    <svg class="brand__graph" viewBox="0 0 320 240" aria-hidden="true">
      <line
        v-for="[from, to] in edges"
        :key="`${from}-${to}`"
        :x1="nodes[from]!.x"
        :y1="nodes[from]!.y"
        :x2="nodes[to]!.x"
        :y2="nodes[to]!.y"
        class="brand__edge"
      />
      <polyline :points="pathPoints" class="brand__path" />
      <circle
        v-for="(node, i) in nodes"
        :key="i"
        :cx="node.x"
        :cy="node.y"
        :r="path.includes(i) ? 9 : 7"
        class="brand__node"
        :class="{ 'is-on-path': path.includes(i), 'is-target': i === path[path.length - 1] }"
      />
    </svg>

    <div class="brand__copy">
      <h2 class="brand__headline">一个账号<br />通行 Acking 全站</h2>
      <p class="brand__desc">在线评测与博客等子站统一使用此账号登录，登录一次即可在各站点间切换。</p>
    </div>

    <p class="brand__footer">Acking 算法实验室 · 统一身份认证</p>
  </aside>
</template>

<style scoped>
.brand {
  position: relative;
  display: flex;
  flex-direction: column;
  padding: 40px;
  overflow: hidden;
  background:
    radial-gradient(circle at 85% 15%, rgb(59 91 253 / 35%), transparent 45%),
    radial-gradient(circle at 10% 90%, rgb(34 211 238 / 18%), transparent 45%),
    var(--color-ink);
  color: #fff;
}

/* Faint dot grid behind the content. */
.brand::before {
  position: absolute;
  inset: 0;
  background-image: radial-gradient(rgb(255 255 255 / 9%) 1px, transparent 1px);
  background-size: 22px 22px;
  content: '';
  mask-image: linear-gradient(180deg, #000 30%, transparent 100%);
  pointer-events: none;
}

.brand > * {
  position: relative;
}

.brand__logo {
  display: flex;
  align-items: center;
  gap: 10px;
}

.brand__mark {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border-radius: 10px;
  background: linear-gradient(135deg, var(--color-primary), var(--color-accent));
}

.brand__name {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.brand__graph {
  width: 100%;
  max-width: 340px;
  margin: auto auto 0;
  padding: 24px 0;
}

.brand__edge {
  stroke: rgb(255 255 255 / 16%);
  stroke-width: 2;
}

.brand__path {
  fill: none;
  stroke: var(--color-accent);
  stroke-width: 3;
  stroke-linecap: round;
  stroke-linejoin: round;
  stroke-dasharray: 360;
  stroke-dashoffset: 360;
  animation: trace 2.4s ease-out 0.3s forwards;
}

.brand__node {
  fill: #1c2640;
  stroke: rgb(255 255 255 / 28%);
  stroke-width: 2;
}

.brand__node.is-on-path {
  fill: #12324a;
  stroke: var(--color-accent);
}

.brand__node.is-target {
  fill: var(--color-accent);
  animation: pulse 2s ease-in-out 2.4s infinite;
}

.brand__copy {
  margin-top: auto;
}

.brand__headline {
  margin: 0;
  font-size: 30px;
  font-weight: 700;
  line-height: 1.35;
}

.brand__desc {
  max-width: 340px;
  margin: 14px 0 0;
  color: rgb(226 232 240 / 72%);
  font-size: 14px;
  line-height: 1.7;
}

.brand__footer {
  margin: 32px 0 0;
  color: rgb(226 232 240 / 45%);
  font-size: 12px;
}

@keyframes trace {
  to {
    stroke-dashoffset: 0;
  }
}

@keyframes pulse {
  50% {
    opacity: 0.55;
  }
}

@media (prefers-reduced-motion: reduce) {
  .brand__path {
    animation: none;
    stroke-dashoffset: 0;
  }

  .brand__node.is-target {
    animation: none;
  }
}
</style>
