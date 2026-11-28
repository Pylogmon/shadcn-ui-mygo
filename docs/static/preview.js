(async () => {
  const mount = document.querySelector("#mygo");
  const status = document.querySelector("#preview-status");
  const observer = new MutationObserver(() => {
    if (mount.querySelector("canvas")) {
      status.hidden = true;
      observer.disconnect();
    }
  });
  observer.observe(mount, { childList: true, subtree: true });

  try {
    const go = new Go();
    const response = await fetch("preview.wasm");
    if (!response.ok) throw new Error(`WASM HTTP ${response.status}`);
    const mime = response.headers.get("Content-Type")?.split(";")[0].trim();
    const result = mime === "application/wasm" && WebAssembly.instantiateStreaming
      ? await WebAssembly.instantiateStreaming(response, go.importObject)
      : await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
    await go.run(result.instance);
    status.textContent = "预览已退出，刷新页面可重新运行。";
    status.hidden = false;
  } catch (error) {
    status.textContent = "预览加载失败，请刷新页面重试。";
    status.hidden = false;
    console.error(error);
  } finally {
    observer.disconnect();
  }
})();
