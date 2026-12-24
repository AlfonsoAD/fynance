<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';

const form = useForm({ email: '', password: '', remember: false });
</script>

<template>
    <main class="mx-auto max-w-sm p-6">
        <h1 class="text-3xl font-extrabold">Entrar</h1>
        <form class="mt-6 grid gap-4" @submit.prevent="form.post('/login', { onError: () => form.reset('password') })">
            <label class="grid gap-1 font-semibold">
                Correo
                <input
                    v-model="form.email"
                    type="email"
                    autocomplete="username"
                    required
                    class="min-h-12 rounded border px-3"
                />
            </label>
            <label class="grid gap-1 font-semibold">
                Contraseña
                <input
                    v-model="form.password"
                    type="password"
                    autocomplete="current-password"
                    required
                    class="min-h-12 rounded border px-3"
                />
            </label>
            <p v-if="form.errors.email" role="alert" class="font-semibold text-red-800">{{ form.errors.email }}</p>
            <button :disabled="form.processing" class="min-h-14 rounded-lg bg-zinc-900 font-extrabold text-white">
                {{ form.processing ? 'Entrando…' : 'Entrar' }}
            </button>
        </form>
    </main>
</template>
