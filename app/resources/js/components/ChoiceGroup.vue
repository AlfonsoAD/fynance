<script setup lang="ts">
import { useId } from 'vue';

defineProps<{ label: string; options: { value: string; label: string }[]; error?: string; inline?: boolean }>();
const model = defineModel<string>({ required: true });
const name = useId();
</script>

<template>
    <fieldset>
        <legend class="mb-2 font-extrabold">{{ label }}</legend>
        <div
            class="grid gap-2"
            :class="inline ? 'grid-flow-col auto-cols-fr' : 'grid-cols-[repeat(auto-fill,minmax(148px,1fr))]'"
        >
            <label
                v-for="option in options"
                :key="option.value"
                class="relative flex min-h-[50px] cursor-pointer items-center rounded-md border border-control px-3.5 py-2 has-checked:border-ink has-checked:bg-space has-checked:text-onspace has-checked:font-extrabold has-checked:shadow-[inset_0_0_0_1px_var(--color-ink)] has-focus-visible:outline-3 has-focus-visible:outline-offset-2 has-focus-visible:outline-ink"
            >
                <input
                    v-model="model"
                    type="radio"
                    :name="name"
                    :value="option.value"
                    class="absolute inset-0 cursor-pointer opacity-0"
                />
                {{ option.label }}
            </label>
        </div>
        <p v-if="error" role="alert" class="mt-2 font-semibold text-out">{{ error }}</p>
    </fieldset>
</template>
