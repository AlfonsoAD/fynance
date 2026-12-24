<script setup lang="ts">
import { useId } from 'vue';

defineOptions({ inheritAttrs: false });
defineProps<{ label: string; hint?: string; error?: string }>();
const model = defineModel<string>({ required: true });
const id = useId();
</script>

<template>
    <div class="grid gap-2">
        <label :for="id" class="font-extrabold">{{ label }}</label>
        <input
            :id="id"
            v-model="model"
            class="field"
            :aria-invalid="!!error"
            :aria-describedby="error || hint ? `${id}-note` : undefined"
            v-bind="$attrs"
        />
        <p v-if="error" :id="`${id}-note`" role="alert" class="font-semibold text-out">{{ error }}</p>
        <p v-else-if="hint" :id="`${id}-note`" class="text-[15px] text-muted">{{ hint }}</p>
    </div>
</template>
