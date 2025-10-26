import './style.css';
import './app.css';
import { SelectSourceDir, SelectDestDir, SortPhotos } from "../wailsjs/go/backend/Sorter.js";

window.addEventListener("DOMContentLoaded", () => {
  console.log("✅ DOMContentLoaded backend готов");
  const srcInput = document.getElementById("srcDir");
  const dstInput = document.getElementById("dstDir");
  const logEl = document.getElementById("log");
  let moveMode = false;

  // ждём пока window.go инициализируется
  const waitForBackend = setInterval(() => {
    if (window.go && window.go.backend && window.go.backend.Sorter) {
      clearInterval(waitForBackend);

      // Кнопка выбора исходной папки
      document.getElementById("btnSrc").addEventListener("click", async () => {
        try {
          console.log("Выбор исходной папки...");
          const dir = await SelectSourceDir();
          console.log("Выбрана папка:", dir);
          if (dir) srcInput.value = dir;
        } catch (error) {
          console.error("Ошибка выбора папки:", error);
          logEl.innerText = "❌ Ошибка выбора папки: " + error;
        }
      });

      // Кнопка выбора папки назначения
      document.getElementById("btnDst").addEventListener("click", async () => {
        try {
          console.log("Выбор целевой папки...");
          const dir = await SelectDestDir();
          console.log("Выбрана папка:", dir);
          if (dir) dstInput.value = dir;
        } catch (error) {
          console.error("Ошибка выбора папки:", error);
          logEl.innerText = "❌ Ошибка выбора папки: " + error;
        }
      });
      
      // Тоггл переключения режима

      const toggleBtn = document.getElementById("toggleMode");
      toggleBtn.addEventListener("click", () => {
        moveMode = !moveMode;
        toggleBtn.textContent = moveMode ? "🚚 Режим: перемещение" : "📋 Режим: копирование";
      });

      // Кнопка запуска сортировки
      document.getElementById('run').addEventListener("click", async () => {
        const srcDir = srcInput.value;
        const dstDir = dstInput.value;
        if (!srcDir || !dstDir || srcDir === dstDir) {
          logEl.innerText = "❌ Укажите исходную и целевую папки";
          return;
        }
        logEl.innerText = "⏳ Идёт сортировка...";
        const result = await window.go.backend.Sorter.SortPhotos(srcDir, dstDir, moveMode);
        logEl.innerText = result;
      });
    }
  }, 50); // проверяем каждые 50 мс
});
