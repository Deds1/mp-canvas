console.log("Script atualizado");
const canvas = document.getElementById("canvas");
const ctx = canvas.getContext("2d");

const color = document.getElementById("color");
const status = document.getElementById("status");

let currentId = null;
let sending = false;
let pendingId = null;
let requestVersion = 0;

async function loadCanvas(id = "current") {
    const version = ++requestVersion;

    const response = await fetch(`/canvas/${id}/`);

    if (!response.ok) {
        throw new Error("Erro ao carregar canvas");
    }

    const buffer = await response.arrayBuffer();

    if (version !== requestVersion) {
        return;
    }

    const bytes = new Uint8Array(buffer);
    const view = new DataView(buffer);

    currentId = new TextDecoder().decode(
        bytes.slice(0, 36)
    );

    const width = view.getUint32(36, true);
    const height = view.getUint32(40, true);

    canvas.width = width;
    canvas.height = height;

    const image = ctx.createImageData(width, height);

    let offset = 44;

    for (let x = 0; x < width; x++) {
        for (let y = 0; y < height; y++) {
            const index = (y * width + x) * 4;

            for (let c = 0; c < 4; c++) {
                image.data[index + c] = bytes[offset++];
            }
        }
    }

    ctx.putImageData(image, 0, 0);
}

async function sendCanvas() {
    const image = ctx.getImageData(
        0, 0, canvas.width, canvas.height
    );

    const bytes = new Uint8Array(
        canvas.width * canvas.height * 4
    );

    let offset = 0;

    for (let x = 0; x < canvas.width; x++) {
        for (let y = 0; y < canvas.height; y++) {
            const index = (y * canvas.width + x) * 4;

            for (let c = 0; c < 4; c++) {
                bytes[offset++] = image.data[index + c];
            }
        }
    }

    const response = await fetch(`/canvas/${currentId}/`, {
        method: "POST",
        headers: {
            "Content-Type": "application/octet-stream"
        },
        body: bytes
    });

    if (!response.ok) {
        throw new Error("Erro ao enviar canvas");
    }

    return response.text();
}

canvas.addEventListener("click", async event => {
    console.log("Clique detectado", currentId, sending);

    if (!currentId || sending) {
        return;
    }

    sending = true;
    requestVersion++;

    const rect = canvas.getBoundingClientRect();

    const x = Math.floor(
        (event.clientX - rect.left) *
        canvas.width / rect.width
    );

    const y = Math.floor(
        (event.clientY - rect.top) *
        canvas.height / rect.height
    );

    ctx.fillStyle = color.value;
    ctx.fillRect(x, y, 1, 1);

    try {
        await sendCanvas();
        pendingId = null;

        await loadCanvas();
    } catch (error) {
        console.error(error);
        status.textContent = "Erro ao atualizar canvas";
    } finally {
        sending = false;

        if (pendingId) {
            pendingId = null;
            loadCanvas().catch(console.error);
        }
    }
});

document.getElementById("eraser").addEventListener("click", () => {
    color.value = "#ffffff";
});

const events = new EventSource("/canvas/watch/");

events.onopen = () => {
    status.textContent = "Conectado ao servidor";
    status.style.color = "green";
};

events.onmessage = event => {
    const id = event.data.trim();

    if (sending) {
        pendingId = id;
        return;
    }

    loadCanvas(id).catch(console.error);
};

events.onerror = () => {
    status.textContent = "Reconectando...";
    status.style.color = "red";
};

loadCanvas().catch(console.error);