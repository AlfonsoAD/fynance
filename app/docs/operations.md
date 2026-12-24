# Operación

## Primer despliegue en Dokploy
1. Crear una aplicación tipo Compose que apunte al repositorio, con ruta `app/compose.yaml`.
2. En una computadora de confianza, crear la llave de respaldos: `age-keygen -o fynance-backup.txt`. Guardar el archivo **fuera del servidor**, en dos lugares. Sin él no se puede restaurar nada.
3. Capturar las variables en Dokploy, nunca en Git:

| Variable | Valor |
|---|---|
| `APP_KEY` | salida de `go run . key:generate --show` |
| `APP_URL` | dirección pública con `https://` |
| `OWNER_DB_PASSWORD`, `APP_DB_PASSWORD` | dos contraseñas largas distintas, solo letras y números |
| `TRUSTED_PROXIES` | red del proxy de Dokploy, por ejemplo `10.0.0.0/8` |
| `MAIL_MAILER`, `MAIL_FROM_ADDRESS`, `RESEND_API_KEY` | proveedor de correo. Con `log` no llegan los correos |
| `BACKUP_RECIPIENT` | llave pública `age1...` del paso 2 |
| `BACKUP_REMOTE` | `offsite:NOMBRE_DEL_BUCKET`, en un almacenamiento compatible con S3 fuera del servidor |
| `OFFSITE_PROVIDER`, `OFFSITE_ENDPOINT`, `OFFSITE_REGION`, `OFFSITE_ACCESS_KEY_ID`, `OFFSITE_SECRET_ACCESS_KEY` | datos de ese almacenamiento |

4. En Dokploy, asignar el dominio al servicio `app`, puerto 8000, con HTTPS. No publicar PostgreSQL.
5. Crear a la primera persona: `docker compose run --rm migrate user:create`. Las demás entran por invitación.

Las migraciones corren solas antes de que arranque cada versión. Si una falla, la versión nueva no arranca.

## Respaldos
Se hace uno al arrancar y otro cada día. Se conservan 30 días. Manual: `docker compose exec backup backup.sh`. Revisar cada semana que el registro diga `backup ok`.

La copia externa aún no se ha probado con un proveedor real: tras configurarla, correr un respaldo manual y confirmar que el archivo llegó. Sin destino externo, perder el servidor es perder también los respaldos.

## Restaurar
Siempre se restaura a una base nueva; la actual no se toca.

```sh
docker compose exec backup verify.sh
docker compose cp fynance-backup.txt backup:/tmp/identity.txt
docker compose exec backup restore.sh /backups/ARCHIVO.dump.age /tmp/identity.txt fynance_restored
docker compose exec backup rm /tmp/identity.txt
```

`restore.sh` falla si algún movimiento no cuadra o si faltan los candados del diario. Comparar la línea `balances` con la de `verify.sh` del momento del respaldo. Para usar la base restaurada, cambiar su nombre en `DATABASE_URL` y volver a desplegar. Ensayarlo antes de invitar a la familia y luego cada mes.

## Volver a una versión anterior
Desplegar el commit anterior. Las migraciones solo agregan, así que la versión previa sigue funcionando. Si hubo daño en los datos, restaurar un respaldo.

## Bitácora
`audit_events` guarda quién cambió accesos, acuerdos, cuentas, presupuestos y pagos programados, y quién descargó movimientos. No contiene montos ni correos y no se puede editar.
