"use strict";

class PhotoConverter {
    constructor() {
        this.dropZone = document.getElementById("drop-zone");
        this.fileInput = document.getElementById("file-input");
        this.qualitySlider = document.getElementById("quality");
        this.qualityDisplay = document.getElementById("quality-value");
        this.losslessToggle = document.getElementById("lossless");
        this.resultsSection = document.getElementById("results");
        this.resultsList = document.getElementById("results-list");
        this.clearBtn = document.getElementById("clear-btn");
        this.downloadAllBtn = document.getElementById("download-all-btn");
        this.presets = document.querySelectorAll(".preset");

        this.convertedFiles = [];

        this.init();
    }

    init() {
        // Drop zone
        this.dropZone.addEventListener("click", () => this.fileInput.click());
        this.dropZone.addEventListener("dragover", (e) => {
            e.preventDefault();
            this.dropZone.classList.add("dragover");
        });
        this.dropZone.addEventListener("dragleave", () => {
            this.dropZone.classList.remove("dragover");
        });
        this.dropZone.addEventListener("drop", (e) => {
            e.preventDefault();
            this.dropZone.classList.remove("dragover");
            this.handleFiles(e.dataTransfer.files);
        });

        // File input
        this.fileInput.addEventListener("change", () => {
            this.handleFiles(this.fileInput.files);
            this.fileInput.value = "";
        });

        // Quality slider
        this.qualitySlider.addEventListener("input", () => {
            this.qualityDisplay.textContent = this.qualitySlider.value;
            this.updateActivePreset();
        });

        // Quality presets
        this.presets.forEach((btn) => {
            btn.addEventListener("click", () => {
                const q = btn.dataset.quality;
                this.qualitySlider.value = q;
                this.qualityDisplay.textContent = q;
                this.presets.forEach((b) => b.classList.remove("active"));
                btn.classList.add("active");
            });
        });

        // Lossless button
        this.losslessBtn = document.getElementById("lossless-btn");
        this.losslessBtn.addEventListener("click", () => {
            this.losslessToggle.checked = !this.losslessToggle.checked;
            const on = this.losslessToggle.checked;
            this.losslessBtn.classList.toggle("active", on);
            this.qualitySlider.disabled = on;
            this.qualitySlider.closest(".quality-control").style.opacity = on
                ? "0.4"
                : "1";
        });

        // Clear
        this.clearBtn.addEventListener("click", () => this.clearResults());

        // Download all
        this.downloadAllBtn.addEventListener("click", () => this.downloadAll());

        // Paste support
        document.addEventListener("paste", (e) => {
            const files = e.clipboardData?.files;
            if (files?.length) this.handleFiles(files);
        });
    }

    handleFiles(fileList) {
        const files = [...fileList].filter(
            (f) => f.type.startsWith("image/") || /\.(bmp|tiff?)$/i.test(f.name),
        );
        if (!files.length) return;

        this.resultsSection.hidden = false;
        files.forEach((file) => this.convertFile(file));
    }

    async convertFile(file) {
        const card = this.createCard(file);
        this.resultsList.prepend(card);

        const quality = this.qualitySlider.value;
        const lossless = this.losslessToggle.checked;

        const formData = new FormData();
        formData.append("image", file);
        formData.append("quality", quality);
        formData.append("lossless", lossless);

        try {
            const response = await fetch("/api/convert", {
                method: "POST",
                body: formData,
            });

            if (!response.ok) {
                throw new Error(await response.text());
            }

            const blob = await response.blob();
            const name = file.name.replace(/\.[^.]+$/, ".webp");

            this.convertedFiles.push({ name, blob });
            this.updateCard(card, file, blob, name, quality, lossless);
        } catch (err) {
            this.errorCard(card, err.message);
        }
    }

    createCard(file) {
        const card = document.createElement("div");
        card.className = "result-card converting";

        const previewUrl = URL.createObjectURL(file);
        card.innerHTML = `
            <div class="result-preview">
                <img src="${previewUrl}" alt="">
            </div>
            <div class="result-info">
                <div class="result-details">
                    <span class="result-name">${this.escape(file.name)}</span>
                    <span class="result-status"><span class="spinner"></span> Converting...</span>
                </div>
            </div>
        `;
        return card;
    }

    updateCard(card, original, webpBlob, name, quality, lossless) {
        card.classList.remove("converting");

        const savings = ((1 - webpBlob.size / original.size) * 100).toFixed(1);
        const smaller = webpBlob.size < original.size;
        const mode = lossless ? "lossless" : "q" + quality;

        card.querySelector(".result-status").innerHTML = `
            <span class="result-meta">
                ${this.formatSize(original.size)} &rarr; ${this.formatSize(webpBlob.size)}
                <span class="savings ${smaller ? "positive" : "negative"}">
                    ${smaller ? "&minus;" : "+"}${Math.abs(savings)}%
                </span>
                <span class="quality-tag">${mode}</span>
            </span>
        `;

        const dl = document.createElement("button");
        dl.className = "btn btn-download";
        dl.textContent = "Download";
        dl.addEventListener("click", (e) => {
            e.stopPropagation();
            this.downloadBlob(name, webpBlob);
        });
        card.querySelector(".result-info").appendChild(dl);
    }

    errorCard(card, message) {
        card.classList.remove("converting");
        card.classList.add("error");
        const status = card.querySelector(".result-status");
        status.innerHTML = "";
        status.textContent = "Error: " + message;
    }

    downloadBlob(name, blob) {
        const a = document.createElement("a");
        a.href = URL.createObjectURL(blob);
        a.download = name;
        a.click();
        URL.revokeObjectURL(a.href);
    }

    downloadAll() {
        this.convertedFiles.forEach(({ name, blob }) => {
            this.downloadBlob(name, blob);
        });
    }

    clearResults() {
        this.resultsList.innerHTML = "";
        this.resultsSection.hidden = true;
        this.convertedFiles = [];
    }

    updateActivePreset() {
        const val = parseInt(this.qualitySlider.value, 10);
        this.presets.forEach((btn) => {
            const q = parseInt(btn.dataset.quality, 10);
            btn.classList.toggle("active", q === val);
        });
    }

    formatSize(bytes) {
        if (bytes < 1024) return bytes + " B";
        if (bytes < 1048576) return (bytes / 1024).toFixed(1) + " KB";
        return (bytes / 1048576).toFixed(1) + " MB";
    }

    escape(str) {
        const el = document.createElement("span");
        el.textContent = str;
        return el.innerHTML;
    }
}

document.addEventListener("DOMContentLoaded", () => new PhotoConverter());
