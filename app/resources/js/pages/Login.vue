<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import TextField from '@/components/TextField.vue';
import GuestLayout from '@/layouts/GuestLayout.vue';

const form = useForm({ email: '', password: '', remember: false });
</script>

<template>
    <GuestLayout title="Entrar">
        <form class="grid gap-5" @submit.prevent="form.post('/login', { onError: () => form.reset('password') })">
            <TextField
                v-model="form.email"
                label="Correo"
                type="email"
                autocomplete="username"
                required
                :error="form.errors.email"
            />
            <TextField
                v-model="form.password"
                label="Contraseña"
                type="password"
                autocomplete="current-password"
                required
                :error="form.errors.password"
            />
            <label class="flex min-h-11 items-center gap-3">
                <input v-model="form.remember" type="checkbox" class="size-[22px] accent-ink" />Mantener mi sesión en
                este equipo
            </label>
            <button class="btn-primary" :disabled="form.processing">
                {{ form.processing ? 'Entrando…' : 'Entrar' }}
            </button>
            <Link href="/forgot-password" class="link">Olvidé mi contraseña</Link>
        </form>
    </GuestLayout>
</template>
