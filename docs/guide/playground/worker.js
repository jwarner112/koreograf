// Runs the compiler away from the page, so that a huge drawing cannot freeze it.
importScripts("wasm_exec.js");

const go = new Go();
const ready = WebAssembly.instantiateStreaming(fetch("koreograf.wasm"), go.importObject).then(({ instance }) => {
  go.run(instance); // defines koreograf
  postMessage({ ready: true });
});
ready.catch((err) => postMessage({ failed: String(err) }));

onmessage = async ({ data }) => {
  await ready;
  postMessage(koreograf(data));
};
