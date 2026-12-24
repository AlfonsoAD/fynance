<script setup lang="ts">
defineProps<{ error: { status: number; message: string } }>();
</script>

<template>
    <main class="mx-auto max-w-xl p-8">
        <h1 class="text-2xl font-extrabold">No pudimos abrir esta página</h1>
        <p class="mt-2">{{ error.message }} ({{ error.status }})</p>
        <a href="/" class="mt-6 inline-block font-semibold underline">Ir al inicio</a>
    </main>
</template>
