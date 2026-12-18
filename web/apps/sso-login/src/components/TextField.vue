<script setup lang="ts">
import { useId } from 'vue'

withDefaults(
  defineProps<{
    label: string
    type?: 'text' | 'email' | 'tel' | 'password'
    placeholder?: string
    autocomplete?: string
    inputmode?: 'text' | 'email' | 'tel' | 'numeric'
    maxlength?: number
    required?: boolean
    disabled?: boolean
    /** Validation message; a non-empty value marks the field invalid. */
    error?: string
  }>(),
  { type: 'text', error: '' },
)

const emit = defineEmits<{ blur: [] }>()

/** Field value bound with v-model. */
const model = defineModel<string>({ required: true })

const inputId = useId()
const errorId = `${inputId}-error`
</script>

<template>
  <div class="field">
    <label class="field__label" :for="inputId">
      {{ label }}<span v-if="required" class="field__required" aria-hidden="true">*</span>
    </label>
    <div class="field__row">
      <div class="field__box" :class="{ 'is-invalid': error, 'is-disabled': disabled }">
        <span v-if="$slots.icon" class="field__icon" aria-hidden="true"><slot name="icon" /></span>
        <input
          :id="inputId"
          v-model="model"
          class="field__input"
          :type="type"
          :placeholder="placeholder"
          :autocomplete="autocomplete"
          :inputmode="inputmode"
          :maxlength="maxlength"
          :required="required"
          :disabled="disabled"
          :aria-invalid="Boolean(error)"
          :aria-describedby="error ? errorId : undefined"
          @blur="emit('blur')"
        />
        <slot name="trailing" />
      </div>
      <slot name="append" />
    </div>
    <p v-if="error" :id="errorId" class="field__error" role="alert">{{ error }}</p>
  </div>
</template>

<style scoped>
.field {
  display: flex;
  flex-direction: column;
}

.field__label {
  margin-bottom: 8px;
  color: var(--color-heading);
  font-size: 14px;
  font-weight: 600;
}

.field__required {
  margin-left: 4px;
  color: var(--color-danger);
}

.field__row {
  display: flex;
  gap: 10px;
}

.field__box {
  display: flex;
  flex: 1;
  align-items: center;
  min-width: 0;
  height: 48px;
  padding: 0 14px;
  border: 1.5px solid var(--color-border);
  border-radius: 12px;
  background: var(--color-field);
  transition: border-color 0.2s, background-color 0.2s, box-shadow 0.2s;
}

.field__box:hover:not(.is-disabled) {
  border-color: var(--color-border-strong);
}

.field__box:focus-within {
  border-color: var(--color-primary);
  background: #fff;
  box-shadow: 0 0 0 4px var(--color-primary-ring);
}

.field__box.is-invalid {
  border-color: var(--color-danger);
  background: #fff;
}

.field__box.is-invalid:focus-within {
  box-shadow: 0 0 0 4px var(--color-danger-ring);
}

.field__box.is-disabled {
  opacity: 0.6;
}

.field__icon {
  display: flex;
  flex: none;
  margin-right: 10px;
  color: var(--color-text-faint);
  transition: color 0.2s;
}

.field__box:focus-within .field__icon {
  color: var(--color-primary);
}

.field__input {
  flex: 1;
  min-width: 0;
  height: 100%;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--color-heading);
  font: inherit;
  font-size: 15px;
  outline: none;
}

.field__input::placeholder {
  color: var(--color-text-faint);
}

.field__input:disabled {
  cursor: not-allowed;
}

.field__error {
  margin: 6px 0 0;
  color: var(--color-danger);
  font-size: 13px;
  line-height: 1.4;
}
</style>
