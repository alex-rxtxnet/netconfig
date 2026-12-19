# Desarrollo

## Pila

El backend utiliza Go, GORM, SQLite y go-git.La interfaz de usuario web utiliza React, TypeScript, Vite y shadcn/ui.Los controladores de dispositivos son perfiles YAML declarativos en lugar de programas Python o Expect personalizados.

## Comprobaciones de backend

```bash
go mod download
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./cmd/netconfigd
```

Las pruebas deben utilizar únicamente dispositivos comprometidos.No confirme credenciales reales, claves maestras, bases de datos de producción, inventarios ni instantáneas recopiladas.

## Comprobaciones de la interfaz de usuario web

```bash
npm ci --prefix web
npm test --prefix web
npm run build --prefix web
```

Los cinco archivos locales deben tener rutas de clave y marcadores de posición de interpolación idénticos.La documentación tiene los mismos siete archivos para cada idioma.Se validan los enlaces relativos y los anclajes de encabezados traducidos.

## Agregar una familia de dispositivos

Comience copiando un perfil en **Perfiles**.Ajuste patrones de avisos, configure comandos, habilite comportamientos y comandos.Establezca `commands_per_session`, retraso y sesiones máximas para dispositivos que no pueden devolver una salida larga en una sola solicitud.Agregue reemplazos para valores volátiles o confidenciales y configure el análisis solo cuando sea necesaria una vista de tabla.

Pruebe contra un dispositivo aislado real.Una prueba SSH genérica exitosa no prueba que un perfil de proveedor funcione.Conserve la producción sin procesar y agregue accesorios desinfectados representativos para los analizadores.

## Flujo de trabajo de contribución

Utilice cambios enfocados con las pruebas.Ejecute todas las comprobaciones antes de enviar.Mantenga la documentación pública libre de direcciones internas, credenciales y metadatos de implementación.Consulte [Perfiles de sondeo](profiles.md) y [Configuración](configuration.md).
