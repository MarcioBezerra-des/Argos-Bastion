# Componentes de referência da interface

Código de apoio da tarefa `docs/prompts/01-interface-noc-soc.md`. Em caso de conflito, a tarefa prevalece.

Correções já aplicadas em relação ao material original:

- **Mapa:** import do `maplibre-gl` ajustado, pois a versão 6 não tem exportação padrão.
- **Mapa:** limpeza do marcador ajustada, pois o original falhava na checagem de tipos.
- **Avatares:** import trocado de `framer-motion` para `motion/react`.

O globo não compila: faltam `route-globe-utils/globe` e `global.css`.

## 1. Fundo de hexágonos (animate-ui), para o login

Instalação: `npx shadcn@latest add @animate-ui/backgrounds-hexagon`

```tsx
import { HexagonBackground } from '@/components/animate-ui/backgrounds/hexagon';

<section className="relative h-[480px] overflow-hidden">
  <HexagonBackground className="absolute inset-0" />
</section>
```

Props: `hexagonSize` (padrão 75, mínimo 50), `hexagonMargin` (padrão 3), `hexagonProps` e `...props` do div. Os `children` aparecem por cima da grade.

**Combinação no login:** camada 1 = chuva Matrix em `<canvas>` (criar, componente próprio, respeitando `prefers-reduced-motion`), camada 2 = hexágonos semitransparentes por cima, camada 3 = card de login de vidro com `backdrop-blur`.

## 2. Formulário de login (Uiverse), adaptar para vidro

Troque `#171717`/`#252525` pelas superfícies de vidro, o hover vermelho do "Forgot Password" pela cor de destaque e os SVGs pelos ícones do lucide-react (`AtSign`, `Lock`). Renomeie as classes genéricas (`.form`, `.field`, `.button1`...) ou converta para Tailwind.

```
From Uiverse.io by Praashoo7 - https://uiverse.io/Praashoo7/brave-moose-56
MIT License, Copyright (c) Praashoo7 (Prashant)
```

```html
<form class="form">
    <p id="heading">Login</p>
    <div class="field">
      <svg class="input-icon"><!-- ícone @ --></svg>
      <input autocomplete="off" placeholder="Username" class="input-field" type="text">
    </div>
    <div class="field">
      <svg class="input-icon"><!-- ícone cadeado --></svg>
      <input placeholder="Password" class="input-field" type="password">
    </div>
    <div class="btn">
      <button class="button1">Login</button>
      <button class="button2">Sign Up</button>
    </div>
    <button class="button3">Forgot Password</button>
</form>
```

```css
.form { display:flex; flex-direction:column; gap:10px; padding:0 2em 0.4em; background-color:#171717; border-radius:25px; transition:.4s ease-in-out; }
.form:hover { transform:scale(1.05); border:1px solid black; }
#heading { text-align:center; margin:2em; color:#fff; font-size:1.2em; }
.field { display:flex; align-items:center; justify-content:center; gap:0.5em; border-radius:25px; padding:0.6em; border:none; outline:none; color:white; background-color:#171717; box-shadow:inset 2px 5px 10px rgb(5,5,5); }
.input-icon { height:1.3em; width:1.3em; fill:white; }
.input-field { background:none; border:none; outline:none; width:100%; color:#d3d3d3; }
.form .btn { display:flex; justify-content:center; flex-direction:row; margin-top:2.5em; }
.button1 { padding:0.5em 1.1em; border-radius:5px; margin-right:0.5em; border:none; outline:none; transition:.4s ease-in-out; background-color:#252525; color:white; }
.button1:hover { background-color:black; color:white; }
.button2 { padding:0.5em 2.3em; border-radius:5px; border:none; outline:none; transition:.4s ease-in-out; background-color:#252525; color:white; }
.button2:hover { background-color:black; color:white; }
.button3 { margin-bottom:3em; padding:0.5em; border-radius:5px; border:none; outline:none; transition:.4s ease-in-out; background-color:#252525; color:white; }
.button3:hover { background-color:red; color:white; }
```

## 3. Ícone de menu hambúrguer animado (Uiverse), no menu lateral do portal

Abre e fecha o menu lateral. Troque a cor `#9941fc` pela cor de destaque.

```
From Uiverse.io by Creatlydev - https://uiverse.io/Creatlydev/pretty-gecko-71
MIT License, Copyright (c) vinodjangid07, vinodjangid07 (Vinod Jangid), Creatlydev (Samir Yangua Ruiz)
```

```html
<input hidden class="check-icon" id="check-icon" name="check-icon" type="checkbox">
<label class="icon-menu" for="check-icon">
  <div class="bar bar--1"></div>
  <div class="bar bar--2"></div>
  <div class="bar bar--3"></div>
</label>
```

```css
.icon-menu { --gap:5px; --height-bar:2.5px; --pos-y-bar-one:0; --pos-y-bar-three:0; --scale-bar:1; --rotate-bar-one:0; --rotate-bar-three:0; width:25px; display:flex; flex-direction:column; gap:var(--gap); cursor:pointer; position:relative; }
.bar { position:relative; height:var(--height-bar); width:100%; border-radius:.5rem; background-color:#9941fc; }
.bar--1 { top:var(--pos-y-bar-one); transform:rotate(var(--rotate-bar-one)); transition:top 200ms 100ms, transform 100ms; }
.bar--2 { transform:scaleX(var(--scale-bar)); transition:transform 150ms 100ms; }
.bar--3 { bottom:var(--pos-y-bar-three); transform:rotate(var(--rotate-bar-three)); transition:bottom 200ms 100ms, transform 100ms; }
.check-icon:checked + .icon-menu > .bar--1 { transition:top 200ms, transform 200ms 100ms; }
.check-icon:checked + .icon-menu > .bar--3 { transition:bottom 200ms, transform 200ms 100ms; }
.check-icon:checked + .icon-menu { --pos-y-bar-one:calc(var(--gap) + var(--height-bar)); --pos-y-bar-three:calc(var(--gap) + var(--height-bar)); --scale-bar:0; --rotate-bar-one:45deg; --rotate-bar-three:-45deg; }
```

## 4. Switch (Uiverse), em configurações ou no toggle "Lembrar-me" do login

Troque o gradiente `#f66`/`#6cf` por cinza (desligado) e cor de destaque (ligado).

```
From Uiverse.io by Shoh2008 - https://uiverse.io/Shoh2008/cowardly-catfish-27
MIT License, Copyright (c) Shoh2008 (c0der)
```

```html
<div class="checkbox-wrapper-25"><input type="checkbox"></div>
```

```css
.checkbox-wrapper-25 input[type="checkbox"] {
  background-image: linear-gradient(hsla(0,0%,0%,.1), hsla(0,0%,100%,.1)), linear-gradient(to right, #f66 50%, #6cf 50%);
  background-size: 100% 100%, 200% 100%; background-position: 0 0, 15px 0; border-radius: 25px;
  box-shadow: inset 0 1px 4px hsla(0,0%,0%,.5), inset 0 0 10px hsla(0,0%,0%,.5), 0 0 0 1px hsla(0,0%,0%,.1), 0 -1px 2px 2px hsla(0,0%,0%,.25), 0 2px 2px 2px hsla(0,0%,100%,.75);
  cursor: pointer; height: 25px; padding-right: 25px; width: 75px; appearance: none; transition: .25s;
}
.checkbox-wrapper-25 input[type="checkbox"]:after {
  background-color: #eee; background-image: linear-gradient(hsla(0,0%,100%,.1), hsla(0,0%,0%,.1)); border-radius: 25px;
  box-shadow: inset 0 1px 1px 1px hsla(0,0%,100%,1), inset 0 -1px 1px 1px hsla(0,0%,0%,.25), 0 1px 3px 1px hsla(0,0%,0%,.5), 0 0 2px hsla(0,0%,0%,.25);
  content: ''; display: block; height: 25px; width: 50px;
}
.checkbox-wrapper-25 input[type="checkbox"]:checked { background-position: 0 0, 35px 0; padding-left: 25px; padding-right: 0; }
```

## 5. Mapa com marcadores (`components/ui/mapcn-marker-label.tsx`), no dashboard

Dependência: `maplibre-gl`. Use o tema escuro. Troque os pontos de Nova York do demo pelos sites/unidades da empresa (dados de exemplo), com a cor do marcador conforme o status.

```tsx
"use client";

import * as MapLibreGL from "maplibre-gl";
import type { MarkerOptions, PopupOptions } from "maplibre-gl";
import "maplibre-gl/dist/maplibre-gl.css";
import {
  createContext,
  forwardRef,
  useCallback,
  useContext,
  useEffect,
  useImperativeHandle,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { createPortal } from "react-dom";

function cn(...inputs: Array<string | false | null | undefined>) {
  return inputs.filter(Boolean).join(" ");
}

const defaultStyles = {
  dark: "https://basemaps.cartocdn.com/gl/dark-matter-gl-style/style.json",
  light: "https://basemaps.cartocdn.com/gl/positron-gl-style/style.json",
};

type Theme = "light" | "dark";

type MapViewport = {
  center: [number, number];
  zoom: number;
  bearing: number;
  pitch: number;
};

type MapStyleOption = string | MapLibreGL.StyleSpecification;
type MapRef = MapLibreGL.Map;

type MapContextValue = {
  map: MapLibreGL.Map | null;
  isLoaded: boolean;
};

const MapContext = createContext<MapContextValue | null>(null);

function getDocumentTheme(): Theme | null {
  if (typeof document === "undefined") return null;
  if (document.documentElement.classList.contains("dark")) return "dark";
  if (document.documentElement.classList.contains("light")) return "light";
  return null;
}

function getSystemTheme(): Theme {
  if (typeof window === "undefined") return "light";
  return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

function useResolvedTheme(themeProp?: Theme): Theme {
  const [detectedTheme, setDetectedTheme] = useState<Theme>(() => getDocumentTheme() ?? getSystemTheme());

  useEffect(() => {
    if (themeProp) return;
    const observer = new MutationObserver(() => {
      const docTheme = getDocumentTheme();
      if (docTheme) setDetectedTheme(docTheme);
    });
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ["class"] });

    const mediaQuery = window.matchMedia("(prefers-color-scheme: dark)");
    const handleSystemChange = (event: MediaQueryListEvent) => {
      if (!getDocumentTheme()) setDetectedTheme(event.matches ? "dark" : "light");
    };
    mediaQuery.addEventListener("change", handleSystemChange);

    return () => {
      observer.disconnect();
      mediaQuery.removeEventListener("change", handleSystemChange);
    };
  }, [themeProp]);

  return themeProp ?? detectedTheme;
}

function useMap() {
  const context = useContext(MapContext);
  if (!context) throw new Error("useMap must be used within a Map component");
  return context;
}

type MapProps = {
  children?: ReactNode;
  className?: string;
  theme?: Theme;
  styles?: { light?: MapStyleOption; dark?: MapStyleOption };
  viewport?: Partial<MapViewport>;
  onViewportChange?: (viewport: MapViewport) => void;
  loading?: boolean;
} & Omit<MapLibreGL.MapOptions, "container" | "style">;

function DefaultLoader() {
  return (
    <div className="absolute inset-0 z-10 flex items-center justify-center bg-background/50 backdrop-blur-xs">
      <div className="flex gap-1">
        <span className="size-1.5 animate-pulse rounded-full bg-muted-foreground/60" />
        <span className="size-1.5 animate-pulse rounded-full bg-muted-foreground/60 [animation-delay:150ms]" />
        <span className="size-1.5 animate-pulse rounded-full bg-muted-foreground/60 [animation-delay:300ms]" />
      </div>
    </div>
  );
}

function getViewport(map: MapLibreGL.Map): MapViewport {
  const center = map.getCenter();
  return {
    center: [center.lng, center.lat],
    zoom: map.getZoom(),
    bearing: map.getBearing(),
    pitch: map.getPitch(),
  };
}

const Map = forwardRef<MapRef, MapProps>(function Map(
  { children, className, theme: themeProp, styles, viewport, onViewportChange, loading = false, ...props },
  ref,
) {
  const containerRef = useRef<HTMLDivElement>(null);
  const [mapInstance, setMapInstance] = useState<MapLibreGL.Map | null>(null);
  const [isLoaded, setIsLoaded] = useState(false);
  const [isStyleLoaded, setIsStyleLoaded] = useState(false);
  const styleTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const internalUpdateRef = useRef(false);
  const resolvedTheme = useResolvedTheme(themeProp);
  const onViewportChangeRef = useRef(onViewportChange);
  onViewportChangeRef.current = onViewportChange;

  const mapStyles = useMemo(
    () => ({ dark: styles?.dark ?? defaultStyles.dark, light: styles?.light ?? defaultStyles.light }),
    [styles],
  );

  useImperativeHandle(ref, () => mapInstance as MapLibreGL.Map, [mapInstance]);

  const clearStyleTimeout = useCallback(() => {
    if (styleTimeoutRef.current) {
      clearTimeout(styleTimeoutRef.current);
      styleTimeoutRef.current = null;
    }
  }, []);

  useEffect(() => {
    if (!containerRef.current) return;
    const map = new MapLibreGL.Map({
      container: containerRef.current,
      style: resolvedTheme === "dark" ? mapStyles.dark : mapStyles.light,
      renderWorldCopies: false,
      attributionControl: { compact: true },
      ...props,
      ...viewport,
    });

    const styleDataHandler = () => {
      clearStyleTimeout();
      styleTimeoutRef.current = setTimeout(() => setIsStyleLoaded(true), 100);
    };
    const loadHandler = () => setIsLoaded(true);
    const moveHandler = () => {
      if (!internalUpdateRef.current) onViewportChangeRef.current?.(getViewport(map));
    };

    map.on("load", loadHandler);
    map.on("styledata", styleDataHandler);
    map.on("move", moveHandler);
    setMapInstance(map);

    return () => {
      clearStyleTimeout();
      map.off("load", loadHandler);
      map.off("styledata", styleDataHandler);
      map.off("move", moveHandler);
      map.remove();
      setMapInstance(null);
      setIsLoaded(false);
      setIsStyleLoaded(false);
    };
  }, []);

  useEffect(() => {
    if (!mapInstance) return;
    const nextStyle = resolvedTheme === "dark" ? mapStyles.dark : mapStyles.light;
    setIsStyleLoaded(false);
    mapInstance.setStyle(nextStyle);
  }, [resolvedTheme, mapStyles, mapInstance]);

  useEffect(() => {
    if (!mapInstance || !viewport) return;
    internalUpdateRef.current = true;
    mapInstance.jumpTo(viewport);
    requestAnimationFrame(() => {
      internalUpdateRef.current = false;
    });
  }, [mapInstance, viewport]);

  const contextValue = useMemo(() => ({ map: mapInstance, isLoaded: isLoaded && isStyleLoaded }), [mapInstance, isLoaded, isStyleLoaded]);

  return (
    <MapContext.Provider value={contextValue}>
      <div ref={containerRef} className={cn("relative h-full w-full", className)}>
        {(!isLoaded || loading) && <DefaultLoader />}
        {mapInstance && children}
      </div>
    </MapContext.Provider>
  );
});

type MarkerContextValue = {
  marker: MapLibreGL.Marker;
  map: MapLibreGL.Map | null;
};

const MarkerContext = createContext<MarkerContextValue | null>(null);

function useMarkerContext() {
  const context = useContext(MarkerContext);
  if (!context) throw new Error("Marker components must be used within MapMarker");
  return context;
}

type MapMarkerProps = {
  longitude: number;
  latitude: number;
  children: ReactNode;
  onClick?: (event: MouseEvent) => void;
  onMouseEnter?: (event: MouseEvent) => void;
  onMouseLeave?: (event: MouseEvent) => void;
  onDragStart?: (lngLat: { lng: number; lat: number }) => void;
  onDrag?: (lngLat: { lng: number; lat: number }) => void;
  onDragEnd?: (lngLat: { lng: number; lat: number }) => void;
} & Omit<MarkerOptions, "element">;

function MapMarker({ longitude, latitude, children, onClick, onMouseEnter, onMouseLeave, onDragStart, onDrag, onDragEnd, draggable = false, ...markerOptions }: MapMarkerProps) {
  const { map } = useMap();
  const callbacksRef = useRef({ onClick, onMouseEnter, onMouseLeave, onDragStart, onDrag, onDragEnd });
  callbacksRef.current = { onClick, onMouseEnter, onMouseLeave, onDragStart, onDrag, onDragEnd };

  const marker = useMemo(() => {
    const markerInstance = new MapLibreGL.Marker({ ...markerOptions, element: document.createElement("div"), draggable }).setLngLat([longitude, latitude]);
    const handleClick = (event: MouseEvent) => callbacksRef.current.onClick?.(event);
    const handleMouseEnter = (event: MouseEvent) => callbacksRef.current.onMouseEnter?.(event);
    const handleMouseLeave = (event: MouseEvent) => callbacksRef.current.onMouseLeave?.(event);
    markerInstance.getElement()?.addEventListener("click", handleClick);
    markerInstance.getElement()?.addEventListener("mouseenter", handleMouseEnter);
    markerInstance.getElement()?.addEventListener("mouseleave", handleMouseLeave);
    markerInstance.on("dragstart", () => {
      const lngLat = markerInstance.getLngLat();
      callbacksRef.current.onDragStart?.({ lng: lngLat.lng, lat: lngLat.lat });
    });
    markerInstance.on("drag", () => {
      const lngLat = markerInstance.getLngLat();
      callbacksRef.current.onDrag?.({ lng: lngLat.lng, lat: lngLat.lat });
    });
    markerInstance.on("dragend", () => {
      const lngLat = markerInstance.getLngLat();
      callbacksRef.current.onDragEnd?.({ lng: lngLat.lng, lat: lngLat.lat });
    });
    return markerInstance;
  }, []);

  useEffect(() => {
    if (!map) return;
    marker.addTo(map);
    return () => {
      marker.remove();
    };
  }, [map, marker]);

  if (marker.getLngLat().lng !== longitude || marker.getLngLat().lat !== latitude) marker.setLngLat([longitude, latitude]);
  if (marker.isDraggable() !== draggable) marker.setDraggable(draggable);

  return <MarkerContext.Provider value={{ marker, map }}>{children}</MarkerContext.Provider>;
}

type MarkerContentProps = {
  children?: ReactNode;
  className?: string;
};

function MarkerContent({ children, className }: MarkerContentProps) {
  const { marker } = useMarkerContext();
  return createPortal(
    <div className={cn("relative cursor-pointer", className)}>{children || <DefaultMarkerIcon />}</div>,
    marker.getElement(),
  );
}

function DefaultMarkerIcon() {
  return <div className="relative h-4 w-4 rounded-full border-2 border-white bg-blue-500 shadow-lg" />;
}

type MarkerTooltipProps = {
  children: ReactNode;
  className?: string;
} & Omit<PopupOptions, "className" | "closeButton" | "closeOnClick">;

function MarkerTooltip({ children, className, ...popupOptions }: MarkerTooltipProps) {
  const { marker, map } = useMarkerContext();
  const container = useMemo(() => document.createElement("div"), []);
  const prevTooltipOptions = useRef(popupOptions);
  const tooltip = useMemo(() => {
    return new MapLibreGL.Popup({ offset: 16, ...popupOptions, closeOnClick: true, closeButton: false }).setMaxWidth("none");
  }, []);

  useEffect(() => {
    if (!map) return;
    tooltip.setDOMContent(container);
    const handleMouseEnter = () => tooltip.setLngLat(marker.getLngLat()).addTo(map);
    const handleMouseLeave = () => tooltip.remove();
    marker.getElement()?.addEventListener("mouseenter", handleMouseEnter);
    marker.getElement()?.addEventListener("mouseleave", handleMouseLeave);
    return () => {
      marker.getElement()?.removeEventListener("mouseenter", handleMouseEnter);
      marker.getElement()?.removeEventListener("mouseleave", handleMouseLeave);
      tooltip.remove();
    };
  }, [container, map, marker, tooltip]);

  if (tooltip.isOpen()) {
    const prev = prevTooltipOptions.current;
    if (prev.offset !== popupOptions.offset) tooltip.setOffset(popupOptions.offset ?? 16);
    if (prev.maxWidth !== popupOptions.maxWidth && popupOptions.maxWidth) tooltip.setMaxWidth(popupOptions.maxWidth ?? "none");
    prevTooltipOptions.current = popupOptions;
  }

  return createPortal(
    <div className={cn("pointer-events-none rounded-md bg-foreground px-2 py-1 text-xs text-balance text-background shadow-md animate-in fade-in-0 zoom-in-95 duration-200 ease-out", className)}>
      {children}
    </div>,
    container,
  );
}

type MarkerLabelProps = {
  children: ReactNode;
  className?: string;
  position?: "top" | "bottom";
};

function MarkerLabel({ children, className, position = "top" }: MarkerLabelProps) {
  const positionClasses = { top: "bottom-full mb-1", bottom: "top-full mt-1" };
  return (
    <div className={cn("absolute left-1/2 -translate-x-1/2 whitespace-nowrap text-[10px] font-medium text-foreground", positionClasses[position], className)}>
      {children}
    </div>
  );
}

export { Map, useMap, MapMarker, MarkerContent, MarkerTooltip, MarkerLabel };
```

Exemplo de uso (demo original, só como referência):

```tsx
import { Map, MapMarker, MarkerContent, MarkerLabel } from "@/components/ui/mapcn-marker-label";

const places = [
  { id: 1, name: "The Metropolitan Museum of Art", label: "Museum", lng: -73.9632, lat: 40.7794 },
  { id: 2, name: "Brooklyn Bridge", label: "Landmark", lng: -73.9969, lat: 40.7061 },
  { id: 3, name: "Grand Central Terminal", label: "Transit", lng: -73.9772, lat: 40.7527 },
];

<Map center={[-73.9851, 40.758]} zoom={10.5}>
  {places.map((place) => (
    <MapMarker key={place.id} longitude={place.lng} latitude={place.lat}>
      <MarkerContent>
        <div className="size-5 cursor-pointer rounded-full border-2 border-white bg-rose-500 shadow-lg transition-transform hover:scale-110" />
        <MarkerLabel position="bottom">{place.label}</MarkerLabel>
      </MarkerContent>
    </MapMarker>
  ))}
</Map>
```

## 6. Globo de rotas (`components/ui/route-globe.tsx`), no dashboard

> ⚠️ **ATENÇÃO:** este componente importa `./route-globe-utils/globe` (funções `drawGlobe`, `landDots`, `rotate`, `slerp`, `toVec` e o tipo `Vec3`) e `./global.css` (classes `.rg`, `.rg__canvas`, `.rg__tip`, `.rg__sr`). **Esses arquivos NÃO foram fornecidos.** Se não existirem no projeto, **pule o globo e avise no relatório final**, sem inventar.

Use como hub a matriz da empresa e como destinos as filiais (dados de exemplo). Adapte o tema `NIGHT` à paleta 60-30-10.

```tsx
"use client";

import { useEffect, useRef, useState, type CSSProperties } from "react";
import {
  drawGlobe,
  landDots,
  rotate,
  slerp,
  toVec,
  type Vec3,
} from "./route-globe-utils/globe";
import "./global.css";

/**
 * Route Globe
 * A dotted globe with flight arcs from one hub. Each route lifts off the surface on a great
 * circle; a comet runs along it and the destination pulses when it lands. Drag to spin; it
 * turns slowly on its own when left alone.
 */

export type Place = { name: string; lon: number; lat: number; note?: string };

const MUSCAT: Place = { name: "Muscat", lon: 58.41, lat: 23.59 };
const DEST: Place[] = [
  { name: "London", lon: -0.13, lat: 51.5, note: "7h 45m" },
  { name: "Istanbul", lon: 28.98, lat: 41.01, note: "4h 50m" },
  { name: "Cairo", lon: 31.24, lat: 30.04, note: "4h 10m" },
  { name: "Nairobi", lon: 36.82, lat: -1.29, note: "5h 05m" },
  { name: "Zanzibar", lon: 39.2, lat: -6.16, note: "5h 30m" },
  { name: "Mumbai", lon: 72.88, lat: 19.08, note: "2h 55m" },
  { name: "Kathmandu", lon: 85.32, lat: 27.72, note: "4h 15m" },
  { name: "Bangkok", lon: 100.5, lat: 13.76, note: "6h 20m" },
  { name: "Kuala Lumpur", lon: 101.69, lat: 3.14, note: "7h 05m" },
  { name: "Manila", lon: 120.98, lat: 14.6, note: "8h 40m" },
];

export type GlobeTheme = {
  ground: string;
  land: string;
  arc: string;
  glow: string;
  text: string;
  muted: string;
};

type Props = {
  hub?: Place;
  places?: Place[];
  theme?: GlobeTheme;
  motion?: "full" | "reduced";
  className?: string;
  style?: CSSProperties;
};

const NIGHT: GlobeTheme = {
  ground: "#06080d",
  land: "#9fb4d6",
  arc: "#ffb547",
  glow: "rgb(90 140 255 / 0.18)",
  text: "#eef2fb",
  muted: "#7c8aa5",
};

export function RouteGlobe({
  hub = MUSCAT,
  places = DEST,
  theme = NIGHT,
  motion = "full",
  className = "",
  style,
}: Props) {
  const host = useRef<HTMLDivElement>(null);
  const canvas = useRef<HTMLCanvasElement>(null);
  const [hover, setHover] = useState<{ p: Place; x: number; y: number } | null>(
    null,
  );

  useEffect(() => {
    const el = host.current,
      cv = canvas.current;
    if (!el || !cv) return;
    const ctx = cv.getContext("2d")!;
    const reduced =
      motion === "reduced" ||
      matchMedia("(prefers-reduced-motion: reduce)").matches;
    const dots = landDots(window.innerWidth < 640 ? 18000 : 30000);
    const H = toVec(hub.lon, hub.lat);
    const routes = places.map((p, i) => ({
      p,
      v: toVec(p.lon, p.lat),
      offset: i / places.length,
    }));
    const RAD = Math.PI / 180;
    const st = {
      yaw: hub.lon * RAD - 0.35,
      tilt: 18 * RAD,
      vy: 0,
      vt: 0,
      drag: false,
      px: 0,
      py: 0,
      last: 0,
      idle: 0,
    };
    let W = 0,
      Hh = 0,
      dpr = 1,
      raf = 0,
      alive = true,
      visible = true,
      t0 = performance.now();
    const pins: { p: Place; x: number; y: number; front: boolean }[] = [];

    const size = () => {
      dpr = Math.min(devicePixelRatio || 1, 2);
      W = el.clientWidth;
      Hh = el.clientHeight;
      cv.width = Math.round(W * dpr);
      cv.height = Math.round(Hh * dpr);
    };
    const project = (
      v: Vec3,
      lift: number,
      r: number,
      cx: number,
      cy: number,
    ) => {
      const [x, y, z] = rotate(v, st.yaw, st.tilt);
      return { x: cx + x * r * lift, y: cy - y * r * lift, z };
    };

    const draw = (now: number) => {
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.clearRect(0, 0, W, Hh);
      const r = Math.min(W, Hh) * 0.4,
        cx = W / 2,
        cy = Hh / 2;
      drawGlobe(
        ctx,
        dots,
        { cx, cy, r, yaw: st.yaw, tilt: st.tilt },
        theme.land,
        Math.max(1.4, r / 150),
        theme.glow,
      );
      const t = (now - t0) / 1000;
      pins.length = 0;
      ctx.lineCap = "round";
      for (const rt of routes) {
        const ang = Math.acos(
          Math.max(
            -1,
            Math.min(1, H[0] * rt.v[0] + H[1] * rt.v[1] + H[2] * rt.v[2]),
          ),
        );
        const height = 0.06 + ang * 0.12;
        const pts: { x: number; y: number; z: number }[] = [];
        for (let k = 0; k <= 48; k++) {
          const u = k / 48;
          pts.push(
            project(
              slerp(H, rt.v, u),
              1 + Math.sin(Math.PI * u) * height,
              r,
              cx,
              cy,
            ),
          );
        }
        // the arc: faint where it passes behind the globe
        ctx.strokeStyle = theme.arc;
        ctx.lineWidth = 1.1;
        for (let k = 0; k < 48; k++) {
          const a = pts[k],
            b = pts[k + 1];
          const hidden = a.z < 0 && Math.hypot(a.x - cx, a.y - cy) < r;
          ctx.globalAlpha = hidden ? 0.06 : 0.38;
          ctx.beginPath();
          ctx.moveTo(a.x, a.y);
          ctx.lineTo(b.x, b.y);
          ctx.stroke();
        }
        // the comet: a bright head with a fading tail, looping with its own offset
        const cycle = 3.6,
          ph = reduced ? 0.999 : (t / cycle + rt.offset) % 1;
        const run = Math.min(1, ph / 0.7);
        const head = Math.floor(run * 48);
        for (let k = Math.max(0, head - 10); k < head; k++) {
          const a = pts[k],
            b = pts[k + 1];
          if (a.z < 0 && Math.hypot(a.x - cx, a.y - cy) < r) continue;
          ctx.globalAlpha = (1 - (head - k) / 10) * 0.95;
          ctx.lineWidth = 2.2;
          ctx.beginPath();
          ctx.moveTo(a.x, a.y);
          ctx.lineTo(b.x, b.y);
          ctx.stroke();
        }
        const end = pts[48];
        const front = end.z > 0;
        pins.push({ p: rt.p, x: end.x, y: end.y, front });
        if (front) {
          ctx.globalAlpha = 1;
          ctx.fillStyle = theme.arc;
          ctx.beginPath();
          ctx.arc(end.x, end.y, 2.6, 0, Math.PI * 2);
          ctx.fill();
          // arrival pulse
          if (ph > 0.7) {
            const k = (ph - 0.7) / 0.3;
            ctx.globalAlpha = 1 - k;
            ctx.lineWidth = 1.4;
            ctx.beginPath();
            ctx.arc(end.x, end.y, 3 + k * 16, 0, Math.PI * 2);
            ctx.stroke();
          }
        }
      }
      // the hub
      const h = project(H, 1, r, cx, cy);
      if (h.z > 0) {
        ctx.globalAlpha = 1;
        ctx.fillStyle = theme.text;
        ctx.beginPath();
        ctx.arc(h.x, h.y, 4, 0, Math.PI * 2);
        ctx.fill();
        ctx.globalAlpha = 0.5 + 0.5 * Math.sin(t * 3);
        ctx.strokeStyle = theme.text;
        ctx.lineWidth = 1.2;
        ctx.beginPath();
        ctx.arc(h.x, h.y, 9, 0, Math.PI * 2);
        ctx.stroke();
      }
      ctx.globalAlpha = 1;
    };

    const tick = (now: number) => {
      raf = 0;
      if (!alive || !visible || document.hidden) return;
      const dt = st.last ? Math.min(0.05, (now - st.last) / 1000) : 0.016;
      st.last = now;
      if (!st.drag) {
        st.yaw += st.vy * dt;
        st.tilt += st.vt * dt;
        st.vy *= Math.pow(0.05, dt);
        st.vt *= Math.pow(0.05, dt);
        if (now - st.idle > 2500) st.yaw += dt * 0.08;
        st.tilt = Math.max(
          -0.9,
          Math.min(0.9, st.tilt + (18 * RAD - st.tilt) * Math.min(1, dt * 0.4)),
        );
      }
      draw(now);
      raf = requestAnimationFrame(tick);
    };
    const start = () => {
      if (reduced) return draw(performance.now());
      if (!raf && alive) {
        st.last = 0;
        raf = requestAnimationFrame(tick);
      }
    };
    const onDown = (e: PointerEvent) => {
      cv.setPointerCapture(e.pointerId);
      st.drag = true;
      st.px = e.clientX;
      st.py = e.clientY;
      st.vy = st.vt = 0;
      el.dataset.dragging = "";
    };
    const onMove = (e: PointerEvent) => {
      if (st.drag) {
        const r = Math.min(W, Hh) * 0.4;
        const dx = e.clientX - st.px,
          dy = e.clientY - st.py;
        st.px = e.clientX;
        st.py = e.clientY;
        st.yaw -= dx / r;
        st.tilt = Math.max(-0.9, Math.min(0.9, st.tilt + dy / r));
        st.vy = (-dx / r) * 30;
        st.vt = (dy / r) * 30;
        st.idle = performance.now();
        if (reduced) draw(performance.now());
        setHover(null);
        return;
      }
      const b = cv.getBoundingClientRect();
      const x = e.clientX - b.left,
        y = e.clientY - b.top;
      const near = pins
        .filter((p) => p.front)
        .map((p) => ({ ...p, d: Math.hypot(p.x - x, p.y - y) }))
        .sort((a, b2) => a.d - b2.d)[0];
      setHover(
        near && near.d < 18 ? { p: near.p, x: near.x, y: near.y } : null,
      );
    };
    const onUp = () => {
      st.drag = false;
      st.idle = performance.now();
      delete el.dataset.dragging;
    };
    cv.addEventListener("pointerdown", onDown);
    cv.addEventListener("pointermove", onMove);
    cv.addEventListener("pointerup", onUp);
    cv.addEventListener("pointercancel", onUp);
    cv.addEventListener("pointerleave", () => setHover(null));
    const ro = new ResizeObserver(() => {
      size();
      draw(performance.now());
    });
    ro.observe(el);
    const io = new IntersectionObserver(([e]) => {
      visible = e.isIntersecting;
      if (visible) start();
    });
    io.observe(el);
    const onVis = () => !document.hidden && start();
    document.addEventListener("visibilitychange", onVis);
    size();
    start();
    return () => {
      alive = false;
      cancelAnimationFrame(raf);
      ro.disconnect();
      io.disconnect();
      document.removeEventListener("visibilitychange", onVis);
      cv.removeEventListener("pointerdown", onDown);
      cv.removeEventListener("pointermove", onMove);
      cv.removeEventListener("pointerup", onUp);
      cv.removeEventListener("pointercancel", onUp);
    };
  }, [hub, places, theme, motion]);

  return (
    <div
      ref={host}
      className={`rg ${className}`}
      style={{
        background: theme.ground,
        color: theme.text,
        ["--rg-muted" as string]: theme.muted,
        ["--rg-arc" as string]: theme.arc,
        ["--rg-ground" as string]: theme.ground,
        ...style,
      }}
    >
      <canvas
        ref={canvas}
        className="rg__canvas"
        role="img"
        aria-label={`A globe with ${places.length} flight routes from ${hub.name}`}
      />
      {hover && (
        <div
          className="rg__tip"
          style={{ left: hover.x, top: hover.y }}
          aria-hidden="true"
        >
          <strong>{hover.p.name}</strong>
          {hover.p.note && (
            <span>
              {hover.p.note} from {hub.name}
            </span>
          )}
        </div>
      )}
      <ul className="rg__sr">
        {places.map((p) => (
          <li key={p.name}>
            {hub.name} to {p.name}
            {p.note ? `, ${p.note}` : ""}
          </li>
        ))}
      </ul>
    </div>
  );
}

export default RouteGlobe;
```

## 7. Avatares da equipe de plantão (`components/ui/masked-avatars.tsx`), no dashboard

Dependência: `motion`. Troque os nomes de exemplo por nomes fictícios de analistas (ex.: "Ana, N2", "Bruno, SOC") e as fotos por iniciais.

```tsx
"use client"
import React, { useState } from "react"
import { cn } from "@/lib/utils"
import { motion } from "motion/react"

interface Avatar {
    avatar: string
    name: string
}

export interface MaskedAvatarsProps {
    avatars?: Avatar[]
    size?: number
    border?: number
    column?: number
    movement?: number
    transition?: number
    ltr?: boolean
    ringed?: boolean
    offset?: number
    blurOnRest?: boolean
    className?: string
}

const defaultAvatars: Avatar[] = [
    { avatar: "https://i.pravatar.cc/150?u=a", name: "Garou" },
    { avatar: "https://i.pravatar.cc/150?u=b", name: "Johan" },
    { avatar: "https://i.pravatar.cc/150?u=c", name: "Light Yagami" },
    { avatar: "https://i.pravatar.cc/150?u=d", name: "Vegeta" },
    { avatar: "https://i.pravatar.cc/150?u=e", name: "Light Yagami" },
]

export function MaskedAvatars({
    avatars = defaultAvatars,
    size = 70,
    border = 8,
    column = 40,
    movement = 0.72,
    transition = 0.18,
    ringed = true,
    offset = -3,
    blurOnRest = true,
    className
}: MaskedAvatarsProps) {
    const [hoveredIndex, setHoveredIndex] = useState<number | null>(null)

    const { dynamicSize, maskImage } = React.useMemo(() => {
        const dynamicSize = `clamp(${size - 20}px, ${size}px, ${size + 30}px)`
        const circle = (border * 2 + size) / 2
        const radX = circle - column - border
        const maskImage = `radial-gradient(${circle}px ${circle}px at ${radX}px 50%, transparent ${circle - 0.5}px, white ${circle}px)`
        return { dynamicSize, maskImage }
    }, [size, border, column])

    const transitionConfig = React.useMemo(() => ({
        type: "spring" as const,
        stiffness: 260,
        damping: 20,
    }), [])

    return (
        <div
            className={cn("relative flex items-center", className)}
            style={{
                gap: `min(6vw, ${size * 0.5}px)`,
                "--size": dynamicSize,
            } as React.CSSProperties}
            role="group"
            aria-label="Animated avatar group"
        >
            <div className="relative flex items-center">
                <ul
                    className="m-0 p-0 list-none grid grid-flow-col content-end"
                    style={{
                        height: column,
                        gridAutoColumns: column,
                        transform: `translateX(${(size - column) * 0.5}px)`,
                    }}
                    role="list"
                >
                    {avatars.map((person, index) => {
                        const isHovered = hoveredIndex === index
                        const isPrevHovered = hoveredIndex === index - 1

                        const baseOffset = -size * 1.5
                        const moveOffset = size * movement

                        const maskPosition = isPrevHovered
                            ? `0 ${baseOffset - moveOffset}px`
                            : isHovered
                                ? `0 ${baseOffset + moveOffset}px`
                                : `0 ${baseOffset}px`

                        return (
                            <motion.li
                                key={index}
                                className="relative grid content-end outline-none pointer-events-none will-change-transform"
                                role="listitem"
                                style={{
                                    width: dynamicSize,
                                    aspectRatio: "1/3",
                                    transform: `translate(
                    ${(size - column) * -0.5}px,
                    ${(size - column) * 0.5}px
                  )`,
                                    zIndex: avatars.length - index,
                                }}
                                tabIndex={0}
                                aria-label={`Avatar of ${person.name}`}
                                onMouseEnter={() => setHoveredIndex(index)}
                                onMouseLeave={() => setHoveredIndex(null)}
                                onFocus={() => setHoveredIndex(index)}
                                onBlur={() => setHoveredIndex(null)}
                                onTouchStart={() => setHoveredIndex(index)}
                            >
                                {ringed && (
                                    <div
                                        className="name absolute left-1/2 text-center uppercase font-mono font-normal pointer-events-none"
                                        aria-hidden="true"
                                        style={{
                                            width: size,
                                            height: size,
                                            borderRadius: "50%",
                                            bottom: 0,
                                            transform: `translate(-50%, ${isHovered ? -movement * 100 : 0
                                                }%)`,
                                            transition: `transform ${transition}s ease-out`,
                                        }}
                                    >
                                        {person.name.split("").map((char, i) => (
                                            <span
                                                key={i}
                                                className="absolute will-change-transform"
                                                style={{
                                                    offsetPath: "border-box",
                                                    offsetDistance: `${(offset + i) * 0.75}ch`,
                                                    offsetAnchor: "50% 130%",
                                                    transform: isHovered
                                                        ? "translate(0, 0)"
                                                        : "translate(0, 100%)",
                                                    filter: isHovered
                                                        ? "blur(0px)"
                                                        : blurOnRest
                                                            ? "blur(4px)"
                                                            : "blur(0px)",
                                                    opacity: isHovered ? 1 : 0,
                                                    transition: `transform ${transition}s ease-out, opacity ${transition}s ease-out, filter ${transition}s ease-out`,
                                                }}
                                            >
                                                {char}
                                            </span>
                                        ))}
                                    </div>
                                )}

                                <div className="avatar-holder absolute inset-0 grid content-end">
                                    <motion.span
                                        className={cn(
                                            "avatar inline-block w-full aspect-square rounded-full relative overflow-hidden pointer-events-auto border-[3px] border-background will-change-transform",
                                            "focus:ring-2 focus:ring-offset-2 focus:ring-foreground"
                                        )}
                                        role="img"
                                        aria-label={person.name}
                                        style={{
                                            maskImage: index === 0 ? "none" : maskImage,
                                            WebkitMaskImage: index === 0 ? "none" : maskImage,
                                            maskSize: "100% 400%",
                                            WebkitMaskSize: "100% 400%",
                                            maskRepeat: "no-repeat",
                                        }}
                                        animate={{
                                            maskPosition: index === 0 ? "0 0" : maskPosition,
                                            y: isHovered ? -movement * 100 + "%" : "0%",
                                            scale: isHovered ? 1.05 : 1,
                                            opacity:
                                                hoveredIndex !== null && hoveredIndex !== index
                                                    ? 0.7
                                                    : 1,
                                        }}
                                        transition={transitionConfig}
                                    >
                                        <img
                                            src={person.avatar}
                                            alt={person.name}
                                            className="absolute inset-0 w-full h-full object-cover bg-muted"
                                        />
                                    </motion.span>
                                </div>

                                <div className="absolute bottom-0 w-full aspect-square pointer-events-auto" />
                            </motion.li>
                        )
                    })}
                </ul>
            </div>
        </div>
    )
}
```

## 8. Ícones animados (animate-ui): Activity, CalendarDays, BellOff, Bell

Dependências: `motion` e o pacote que fornece `@animate-ui/react/icons` (o Júnior 1 resolve: pacote npm ou registry do shadcn do animate-ui). Salve cada um em `components/animate-ui/icons/<nome>.tsx`.

Onde usar: **Activity** nos cards de tráfego/saúde, **Bell** no sino de alertas do topo (anima quando chega alerta novo), **BellOff** para alertas silenciados e **CalendarDays** no plantão/agenda.

### activity.tsx

```tsx
'use client';

import * as React from 'react';
import { motion, type Variants } from 'motion/react';

import {
  getVariants,
  useAnimateIconContext,
  IconWrapper,
  type IconProps,
} from '@animate-ui/react/icons';

type ActivityProps = IconProps<keyof typeof animations>;

const animations = {
  default: {
    path: {
      initial: { opacity: 1, pathLength: 1, pathOffset: 0 },
      animate: {
        opacity: [0, 1],
        pathLength: [0, 1],
        pathOffset: [1, 0],
        transition: { duration: 0.8, ease: 'easeInOut', opacity: { duration: 0.01 } },
      },
    },
  } satisfies Record<string, Variants>,
  'default-return': {
    path: {
      initial: { opacity: 1, pathLength: 1, pathOffset: 0 },
      animate: {
        opacity: [0, 1, 1, 1],
        pathLength: [0, 1, 0, 1],
        pathOffset: [1, 0, 0.01, 0],
        transition: { duration: 2.5, ease: 'easeInOut', opacity: { duration: 0.01 } },
      },
    },
  } satisfies Record<string, Variants>,
  'default-loop': {
    path: {
      initial: { opacity: 1, pathLength: 1, pathOffset: 0 },
      animate: {
        opacity: [0, 1, 1, 1, 1],
        pathLength: [0, 1, 0, 1, 0],
        pathOffset: [1, 0, 0.01, 0, 0.999],
        transition: {
          duration: 3,
          ease: 'easeInOut',
          repeat: Infinity,
          repeatType: 'loop',
          opacity: { duration: 0.01 },
        },
      },
    },
  } satisfies Record<string, Variants>,
} as const;

function IconComponent({ size, ...props }: ActivityProps) {
  const { controls } = useAnimateIconContext();
  const variants = getVariants(animations);

  return (
    <motion.svg
      xmlns="http://www.w3.org/2000/svg"
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      {...props}
    >
      <motion.path
        d="M22 12h-2.48a2 2 0 0 0-1.93 1.46l-2.35 8.36a.25.25 0 0 1-.48 0L9.24 2.18a.25.25 0 0 0-.48 0l-2.35 8.36A2 2 0 0 1 4.49 12H2"
        variants={variants.path}
        initial="initial"
        animate={controls}
      />
    </motion.svg>
  );
}

function Activity(props: ActivityProps) {
  return <IconWrapper icon={IconComponent} {...props} />;
}

export {
  animations,
  Activity,
  Activity as ActivityIcon,
  type ActivityProps,
  type ActivityProps as ActivityIconProps,
};
```

### calendar-days.tsx

```tsx
'use client';

import * as React from 'react';
import { motion, type Variants } from 'motion/react';

import {
  getVariants,
  useAnimateIconContext,
  IconWrapper,
  type IconProps,
} from '@animate-ui/react/icons';

type CalendarDaysProps = IconProps<keyof typeof animations>;

const animations = {
  default: {
    day1: { initial: { opacity: 1 }, animate: { opacity: [0, 0, 1], transition: { duration: 1, times: [0, 0.1, 0.18], ease: 'easeOut' } } },
    day2: { initial: { opacity: 1 }, animate: { opacity: [0, 0, 1], transition: { duration: 1, times: [0, 0.22, 0.3], ease: 'easeOut' } } },
    day3: { initial: { opacity: 1 }, animate: { opacity: [0, 0, 1], transition: { duration: 1, times: [0, 0.34, 0.42], ease: 'easeOut' } } },
    day4: { initial: { opacity: 1 }, animate: { opacity: [0, 0, 1], transition: { duration: 1, times: [0, 0.46, 0.54], ease: 'easeOut' } } },
    day5: { initial: { opacity: 1 }, animate: { opacity: [0, 0, 1], transition: { duration: 1, times: [0, 0.58, 0.66], ease: 'easeOut' } } },
    day6: { initial: { opacity: 1 }, animate: { opacity: [0, 0, 1], transition: { duration: 1, times: [0, 0.7, 0.78], ease: 'easeOut' } } },
  } satisfies Record<string, Variants>,
} as const;

function IconComponent({ size, ...props }: CalendarDaysProps) {
  const { controls } = useAnimateIconContext();
  const variants = getVariants(animations);

  return (
    <motion.svg
      xmlns="http://www.w3.org/2000/svg"
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      {...props}
    >
      <path d="M8 2v3" />
      <path d="M16 2v3" />
      <rect x={3} y={3} width={18} height={18} rx={2} />
      <path d="M3 9h18" />
      <motion.path d="M8 13h.01" variants={variants.day1} initial="initial" animate={controls} />
      <motion.path d="M12 13h.01" variants={variants.day2} initial="initial" animate={controls} />
      <motion.path d="M16 13h.01" variants={variants.day3} initial="initial" animate={controls} />
      <motion.path d="M8 17h.01" variants={variants.day4} initial="initial" animate={controls} />
      <motion.path d="M12 17h.01" variants={variants.day5} initial="initial" animate={controls} />
      <motion.path d="M16 17h.01" variants={variants.day6} initial="initial" animate={controls} />
    </motion.svg>
  );
}

function CalendarDays(props: CalendarDaysProps) {
  return <IconWrapper icon={IconComponent} {...props} />;
}

export {
  animations,
  CalendarDays,
  CalendarDays as CalendarDaysIcon,
  type CalendarDaysProps,
  type CalendarDaysProps as CalendarDaysIconProps,
};
```

### bell-off.tsx

```tsx
'use client';

import * as React from 'react';
import { motion, type Variants } from 'motion/react';

import {
  getVariants,
  useAnimateIconContext,
  IconWrapper,
  type IconProps,
} from '@animate-ui/react/icons';

type BellOffProps = IconProps<keyof typeof animations>;

const animations = {
  default: {
    group: {
      initial: { rotate: 0 },
      animate: {
        rotate: [0, 5, -4, 2, -1, 0],
        transformOrigin: 'top center',
        transition: { duration: 0.7, ease: 'easeInOut' },
      },
    },
    path1: {
      initial: { x: 0 },
      animate: { x: [0, -3, 2, -1, 0], transition: { duration: 0.8, ease: 'easeInOut' } },
    },
    path2: {},
    path3: {},
    path4: {},
  } satisfies Record<string, Variants>,
  off: {
    path1: {},
    path2: {},
    path3: {
      initial: { opacity: 0, pathLength: 0 },
      animate: { opacity: 1, pathLength: 1, transition: { duration: 0.6, ease: 'easeInOut' } },
    },
    path4: {},
  } satisfies Record<string, Variants>,
} as const;

function IconComponent({ size, ...props }: BellOffProps) {
  const { controls } = useAnimateIconContext();
  const variants = getVariants(animations);

  return (
    <motion.svg
      xmlns="http://www.w3.org/2000/svg"
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      {...props}
    >
      <motion.g variants={variants.group} initial="initial" animate={controls}>
        <motion.path d="M10.268 21a2 2 0 0 0 3.464 0" variants={variants.path1} initial="initial" animate={controls} />
        <motion.path d="M17 17H4a1 1 0 0 1-.74-1.673C4.59 13.956 6 12.499 6 8a6 6 0 0 1 .258-1.742" variants={variants.path2} initial="initial" animate={controls} />
        <motion.path d="M8.668 3.01A6 6 0 0 1 18 8c0 2.687.77 4.653 1.707 6.05" variants={variants.path4} initial="initial" animate={controls} />
      </motion.g>
      <motion.path d="m2 2 20 20" variants={variants.path3} initial="initial" animate={controls} />
    </motion.svg>
  );
}

function BellOff(props: BellOffProps) {
  return <IconWrapper icon={IconComponent} {...props} />;
}

export {
  animations,
  BellOff,
  BellOff as BellOffIcon,
  type BellOffProps,
  type BellOffProps as BellOffIconProps,
};
```

### bell.tsx

```tsx
'use client';

import * as React from 'react';
import { motion, type Variants } from 'motion/react';

import {
  getVariants,
  useAnimateIconContext,
  IconWrapper,
  type IconProps,
} from '@animate-ui/react/icons';

type BellProps = IconProps<keyof typeof animations>;

const animations = {
  default: {
    group: {
      initial: { rotate: 0 },
      animate: {
        rotate: [0, 20, -10, 10, -5, 3, 0],
        transformOrigin: 'top center',
        transition: { duration: 0.9, ease: 'easeInOut' },
      },
    },
    path1: {
      initial: { x: 0 },
      animate: { x: [0, -6, 5, -5, 4, -3, 2, 0], transition: { duration: 1.1, ease: 'easeInOut' } },
    },
    path2: {},
  } satisfies Record<string, Variants>,
} as const;

function IconComponent({ size, ...props }: BellProps) {
  const { controls } = useAnimateIconContext();
  const variants = getVariants(animations);

  return (
    <motion.svg
      xmlns="http://www.w3.org/2000/svg"
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      variants={variants.group}
      initial="initial"
      animate={controls}
      {...props}
    >
      <motion.path d="M10.268 21a2 2 0 0 0 3.464 0" variants={variants.path1} initial="initial" animate={controls} />
      <motion.path
        d="M3.262 15.326A1 1 0 0 0 4 17h16a1 1 0 0 0 .74-1.673C19.41 13.956 18 12.499 18 8A6 6 0 0 0 6 8c0 4.499-1.411 5.956-2.738 7.326"
        variants={variants.path2}
        initial="initial"
        animate={controls}
      />
    </motion.svg>
  );
}

function Bell(props: BellProps) {
  return <IconWrapper icon={IconComponent} {...props} />;
}

export {
  animations,
  Bell,
  Bell as BellIcon,
  type BellProps,
  type BellProps as BellIconProps,
};
```
