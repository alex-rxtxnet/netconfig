# Desarrollo

## Pila tecnológica

El backend utiliza Go, GORM, SQLite y go-git. La interfaz web utiliza React, TypeScript, Vite y shadcn/ui. Los controladores de dispositivos son perfiles de sondeo versionados que se editan mediante la interfaz web, no programas independientes de Python o Expect.

## Comprobaciones del backend

```bash
go mod download
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./cmd/netconfigd
```

Las pruebas utilizan únicamente fixtures incluidos en el repositorio. No proporcione credenciales reales, claves maestras, bases de datos de producción, inventarios ni instantáneas recopiladas.

## Comprobaciones de la interfaz web

```bash
npm ci --prefix web
npm test --prefix web
npm run build --prefix web
```

Los cinco archivos de configuración regional deben tener rutas de claves y marcadores de interpolación idénticos. La documentación contiene los mismos trece archivos para cada idioma. Los enlaces relativos y los anclajes de encabezados traducidos se comprueban automáticamente.

## Cómo añadir una familia de dispositivos

Comience copiando un perfil en **Profiles**. Configure los patrones de indicadores, los comandos iniciales de sesión y el comportamiento enable. Establezca **Commands per session**, **Delay between sessions** y **Maximum sessions** para dispositivos que no puedan devolver resultados largos en una solicitud. Añada reemplazos para valores cambiantes o confidenciales. Configure el análisis de resultados solo cuando necesite una vista de tabla.

Pruebe el perfil en un dispositivo aislado real. Una prueba SSH genérica correcta no demuestra que funcione un perfil de fabricante. Conserve el resultado sin procesar y añada fixtures representativos y depurados para los analizadores.

## Proceso de contribución

Realice cambios pequeños y específicos con pruebas. Ejecute todas las comprobaciones antes de enviarlos. La documentación pública no debe contener direcciones internas, credenciales ni metadatos de despliegue.

Consulte [Perfiles de sondeo](getting-started/profiles.md) y [Configuración](configuration.md).
