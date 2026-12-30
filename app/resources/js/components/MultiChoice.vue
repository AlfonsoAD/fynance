<script setup lang="ts" generic="T extends string | number">
defineProps<{ label: string; options: { value: T; label: string }[]; hint?: string; error?: string }>();
const model = defineModel<T[]>({ required: true });
</script>

<template>
    <fieldset>
        <legend class="mb-2 font-extrabold">{{ label }}</legend>
        <div class="grid grid-cols-[repeat(auto-fill,minmax(130px,1fr))] gap-2">
            <label
                v-for="option in options"
                :key="option.value"
                class="flex min-h-[50px] cursor-pointer items-center gap-3 rounded-md border border-control px-3.5 py-2 has-checked:border-ink has-checked:bg-space has-checked:text-onspace has-checked:font-extrabold has-focus-visible:outline-3 has-focus-visible:outline-offset-2 has-focus-visible:outline-ink"
            >
                <input
                    v-model="model"
                    type="checkbox"
                    :value="option.value"
                    class="size-5 shrink-0 accent-ink checked:accent-onspace"
                />
                <span class="min-w-0 wrap-anywhere">{{ option.label }}</span>
            </label>
        </div>
        <p v-if="error" role="alert" class="mt-2 font-semibold text-out">{{ error }}</p>
        <p v-else-if="hint" class="mt-2 text-[15px] text-muted">{{ hint }}</p>
    </fieldset>
</template>
