<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import TextField from '@/components/TextField.vue';
import GuestLayout from '@/layouts/GuestLayout.vue';

const form = useForm({ email: '' });
</script>

<template>
    <GuestLayout title="¿Olvidaste tu contraseña?">
        <form class="grid gap-5" @submit.prevent="form.post('/forgot-password', { onSuccess: () => form.reset() })">
            <p>Escribe tu correo para recibir un enlace y crear una nueva.</p>
            <TextField
                v-model="form.email"
                label="Correo"
                type="email"
                autocomplete="username"
                required
                :error="form.errors.email"
            />
            <button class="btn-primary" :disabled="form.processing">
                {{ form.processing ? 'Enviando…' : 'Enviar enlace' }}
            </button>
            <Link href="/login" class="link">Volver a entrar</Link>
        </form>
    </GuestLayout>
</template>
