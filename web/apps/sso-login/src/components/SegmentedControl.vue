<script setup lang="ts" generic="T extends string">
withDefaults(
  defineProps<{
    /** Selectable segments in display order. */
    options: readonly { value: T; label: string }[]
    /** Accessible name for the whole group. */
    label: string
    /** `tabs` renders an underlined tab strip; `pill` renders a compact segmented switch. */
    variant?: 'tabs' | 'pill'
    disabled?: boolean
  }>(),
  { variant: 'pill' },
)

/** Currently selected segment value. */
const model = defineModel<T>({ required: true })
</script>

<template>
  <div class="segmented" :class="`segmented--${variant}`" role="radiogroup" :aria-label="label">
    <button
      v-for="option in options"
      :key="option.value"
      type="button"
      role="radio"
      class="segmented__item"
      :class="{ 'is-active': option.value === model }"
      :aria-checked="option.value === model"
      :disabled="disabled"
      @click="model = option.value"
    >
      {{ option.label }}
    </button>
  </div>
</template>

<style scoped>
.segmented {
  display: flex;
}

.segmented__item {
  border: 0;
  background: transparent;
  color: var(--color-text-muted);
  font: inherit;
  cursor: pointer;
  transition: background-color 0.2s, color 0.2s, box-shadow 0.2s, border-color 0.2s;
}

.segmented__item:hover:not(:disabled, .is-active) {
  color: var(--color-heading);
}

.segmented__item:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

.segmented__item:disabled {
  cursor: not-allowed;
}

/* Underlined tabs for the primary login method switch. */
.segmented--tabs {
  gap: 28px;
  border-bottom: 1px solid var(--color-border);
}

.segmented--tabs .segmented__item {
  position: relative;
  padding: 0 0 12px;
  font-size: 16px;
  font-weight: 600;
}

.segmented--tabs .segmented__item::after {
  position: absolute;
  right: 0;
  bottom: -1px;
  left: 0;
  height: 2px;
  border-radius: 2px;
  background: var(--color-primary);
  content: '';
  transform: scaleX(0);
  transition: transform 0.2s;
}

.segmented--tabs .segmented__item.is-active {
  color: var(--color-heading);
}

.segmented--tabs .segmented__item.is-active::after {
  transform: scaleX(1);
}

/* Compact switch for secondary choices such as the identifier type. */
.segmented--pill {
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  border-radius: 10px;
  background: var(--color-field-strong);
}

.segmented--pill .segmented__item {
  padding: 6px 14px;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 600;
}

.segmented--pill .segmented__item.is-active {
  background: #fff;
  color: var(--color-heading);
  box-shadow: 0 1px 3px rgb(15 23 42 / 12%);
}
</style>
