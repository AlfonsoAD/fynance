<script setup lang="ts">
import { onMounted, ref } from 'vue';

defineProps<{ label: string; form: string; error?: string; currency?: string }>();
const model = defineModel<string>({ required: true });
const input = ref<HTMLInputElement>();
const focus = () => input.value?.focus();

defineExpose({ focus });
onMounted(focus);
</script>

<template>
    <div class="mt-4 max-w-[560px]">
        <label for="amount" class="font-semibold">{{ label }}</label>
        <div
            class="mt-1 flex items-baseline gap-2 border-b-[3px] border-ink focus-within:shadow-[0_3px_0_var(--color-ink)]"
        >
            <span aria-hidden="true" class="text-[34px] font-extrabold md:text-[44px]">$</span>
            <input
                id="amount"
                ref="input"
                v-model="model"
                :form="form"
                inputmode="decimal"
                autocomplete="off"
                placeholder="0.00"
                :aria-invalid="!!error"
                aria-describedby="amount-error"
                class="w-full min-w-0 flex-1 bg-transparent py-1 text-[clamp(40px,14vw,56px)] leading-[1.1] font-extrabold tracking-[-0.03em] outline-0 placeholder:text-ink/40 md:text-[72px]"
            />
            <small>{{ currency ?? 'MXN' }}</small>
        </div>
        <p id="amount-error" role="alert" class="mt-2 font-extrabold empty:hidden">{{ error }}</p>
    </div>
</template>
