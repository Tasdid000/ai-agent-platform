
FROM emscripten/emsdk
WORKDIR /src
COPY echo.c .
RUN emcc echo.c -O3 -s WASM=1 -o echo.wasm
