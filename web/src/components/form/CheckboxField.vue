<script setup lang="ts">
defineOptions({ inheritAttrs: false })

defineProps<{ label: string }>()
const model = defineModel<boolean>({ required: true })
</script>

<template>
  <label class="checkbox-field">
    <input v-model="model" type="checkbox" v-bind="$attrs" />
    {{ label }}
    <slot />
  </label>
</template>

<style scoped>
.checkbox-field {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
}
</style>
