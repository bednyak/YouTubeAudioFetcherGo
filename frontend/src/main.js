import "./style.css";
import { FetchAudioFromVideo, ChooseFolder, Quit } from "../wailsjs/go/main/App";
import { EventsOn } from "../wailsjs/runtime/runtime";

// elements
const urlInput = document.getElementById("url");
const folderInput = document.getElementById("folder");
const fetchBtn = document.getElementById("fetchBtn");
const browseBtn = document.getElementById("browseBtn");
const cancelBtn = document.getElementById("cancelBtn");
const statusLabel = document.getElementById("status");
const progressBar = document.getElementById("progress-bar");

// ---------- UI CONTROL ----------

function setUI(enabled) {
  urlInput.disabled = !enabled;
  folderInput.disabled = !enabled;
  fetchBtn.disabled = !enabled;
  browseBtn.disabled = !enabled;
}

// ---------- EVENTS ----------

EventsOn("download:status", (msg) => {
  statusLabel.innerText = msg;
  setUI(false);
});

EventsOn("download:progress", (p) => {
  progressBar.style.width = p + "%";
});

EventsOn("download:done", () => {
  statusLabel.innerText = "Ready";
  progressBar.style.width = "0%";
  setUI(true);
});

EventsOn("download:error", (err) => {
  statusLabel.innerText = "Error: " + err;
  progressBar.style.width = "0%";
  setUI(false);
});

// ---------- BUTTONS ----------

browseBtn.onclick = async () => {
  const folder = await ChooseFolder();
  if (folder) folderInput.value = folder;
};

fetchBtn.onclick = async () => {
  const url = urlInput.value.trim();
  const folder = folderInput.value.trim();

  if (!url || !folder) {
    alert("Fill all fields");
    return;
  }

  setUI(false);
  statusLabel.innerText = "Fetching...";

  try {
    await FetchAudioFromVideo(url, folder);
    statusLabel.innerText = "Done ✅";
  } catch (err) {
    alert(err);
    statusLabel.innerText = "Error ❌";
  }

  setUI(true);
};

cancelBtn.onclick = () => Quit();