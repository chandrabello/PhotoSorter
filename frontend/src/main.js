import './style.css';
import './app.css';
import { SortPhotos } from '../wailsjs/go/backend/Sorter';

document.querySelector('#app').innerHTML = `
<div>
  <h1>Photo Sorter</h1>
  <div>
    <label>Исходная папка:</label>
    <input type="text" id="srcDir" />
    <button id="chooseSrc">Выбрать</button>
  </div>
  <div>
    <label>Папка назначения:</label>
    <input type="text" id="dstDir" />
    <button id="chooseDst">Выбрать</button>
  </div>
  <div>
    <button id="run">Сортировать</button>
  </div>
  <pre id="log"></pre>
</div>
`;

const srcInput = document.getElementById('srcDir');
const dstInput = document.getElementById('dstDir');
const logEl = document.getElementById('log');

// Кнопки выбора папки
document.getElementById('chooseSrc').onclick = async () => {
    const folder = await window.runtime.OpenDirectoryDialog();
    if (folder) srcInput.value = folder;
};
document.getElementById('chooseDst').onclick = async () => {
    const folder = await window.runtime.OpenDirectoryDialog();
    if (folder) dstInput.value = folder;
};

// Кнопка запуска сортировки
document.getElementById('run').onclick = async () => {
    const srcDir = srcInput.value;
    const dstDir = dstInput.value;
    if (!srcDir || !dstDir || srcDir == dstDir) {
        logEl.innerText = "❌ Укажите исходную и целевую папки";
        return;
    }
    logEl.innerText = "⏳ Идёт сортировка...";
    try {
        const result = await SortPhotos(srcDir, dstDir, false);
        logEl.innerText = result;
    } catch (err) {
        logEl.innerText = "❌ Ошибка: " + err;
    }
};
