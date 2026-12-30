<script setup lang="ts">
import { useId } from 'vue';
import MoneyInput from '@/components/MoneyInput.vue';
import { addZeros } from '@/lib/money';

defineOptions({ inheritAttrs: false });
defineProps<{ label: string; hint?: string; error?: string; money?: boolean }>();
const model = defineModel<string>({ required: true });
const id = useId();
</script>

<template>
    <div class="grid gap-2">
        <label :for="id" class="font-extrabold">{{ label }}</label>
        <div v-if="money" class="flex gap-2">
            <MoneyInput
                :id="id"
                v-model="model"
                class="field min-w-0 flex-1"
                placeholder="0.00"
                :aria-invalid="!!error"
                :aria-describedby="error || hint ? `${id}-note` : undefined"
                v-bind="$attrs"
            />
            <button
                type="button"
                class="btn-key"
                aria-label="Agregar dos ceros"
                @mousedown.prevent
                @click="model = addZeros(model)"
            >
                00
            </button>
        </div>
        <input
            v-else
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
