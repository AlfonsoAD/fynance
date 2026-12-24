<script setup lang="ts">
import { Link } from '@inertiajs/vue3';

defineProps<{ name: string }>();
</script>

<template>
    <main class="mx-auto max-w-xl p-6">
        <h1 class="text-3xl font-extrabold">Hola, {{ name }}</h1>
        <Link href="/logout" method="post" as="button" class="mt-6 min-h-12 font-semibold underline">Salir</Link>
    </main>
</template>
