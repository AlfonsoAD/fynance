<script setup lang="ts">
defineProps<{ label: string; processing: boolean; error?: string }>();
</script>

<template>
    <div
        class="fixed inset-x-0 bottom-0 z-10 bg-white px-5 pt-3 pb-[max(14px,env(safe-area-inset-bottom))] md:static md:px-0 md:pt-5"
    >
        <p role="alert" class="mb-2.5 font-semibold text-out empty:hidden">{{ error }}</p>
        <button class="btn-primary" :disabled="processing" :aria-busy="processing">
            {{ processing ? 'Guardando…' : label }}
        </button>
    </div>
</template>
