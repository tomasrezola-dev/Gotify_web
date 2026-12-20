
let player;
let deviceId;

// Obtener el token desde nuestro backend.
async function getAccessToken() {
    const response = await fetch("/api/token", {
        cache: "no-store"
    });

    if (!response.ok) {
        throw new Error("No se pudo obtener el token");
    }

    const data = await response.json();
    return data.access_token;
}

// Spotify ejecuta esta función cuando termina de cargar el SDK.
window.onSpotifyWebPlaybackSDKReady = () => {
    player = new Spotify.Player({
        name: "Gotify",
        getOAuthToken: async (callback) => {
            try {
                const token = await getAccessToken();
                callback(token);
            } catch (error) {
                console.error("Error obteniendo token:", error);
            }
        },
        volume: 0.5
    });

    player.addListener("ready", ({ device_id }) => {
        deviceId = device_id;

        console.log("Reproductor conectado:", deviceId);
    });

    player.addListener("not_ready", ({ device_id }) => {
        console.warn("Dispositivo desconectado:", device_id);
    });

    player.addListener("authentication_error", ({ message }) => {
        console.error("Error de autenticación:", message);
    });

    player.addListener("account_error", ({ message }) => {
        console.error("Error de cuenta:", message);
    });

    player.addListener("playback_error", ({ message }) => {
        console.error("Error de reproducción:", message);
    });

    player.connect();

    const playPauseButton = document.getElementById("playPauseButton");
    playPauseButton.addEventListener("click", () => {
        player.togglePlay();
    });

    player.addListener("player_state_changed", (state) => {
        if (!state) return;

        const icon = playPauseButton.querySelector(".icon");

        if (state.paused) {
            icon.textContent = "▶";
        } else {
            icon.textContent = "Ⅱ";
        }
    });

    const previousButton = document.getElementById("previousButton");
    previousButton.addEventListener("click", () => {
        player.previousTrack();
    });

    const nextButton = document.getElementById("nextButton");
    nextButton.addEventListener("click", () => {
        player.nextTrack();
    });

    const volumeControl = document.getElementById("volumeControl");
    volumeControl.addEventListener("input", async() => {
        const volume = Number(volumeControl.value) / 100;
        await player.setVolume(volume);
    });
};

// Reproducir una canción.
async function playTrack(id, type) {
    try {
        if (!player || !deviceId) {
            throw new Error("El reproductor todavía no está conectado");
        }

        const token = await getAccessToken();

        await player.activateElement();
        let body;

        if (type === "track") {
            body = JSON.stringify({
                context_uri: "spotify:playlist:0CDTNVavN69lCmqn6cKW0R",
                offset: {
                    uri: "spotify:track:" + id
                }
            })
        } else {
            body = JSON.stringify({
                context_uri: "spotify:playlist:" + id,
            })
        }

        const response = await fetch(
            "https://api.spotify.com/v1/me/player/play?device_id=" +
            encodeURIComponent(deviceId),
            {
                method: "PUT",
                headers: {
                    "Authorization": "Bearer " + token,
                    "Content-Type": "application/json"
                },
                body: body
            }
        );

        if (!response.ok) {
            throw new Error(
                `Spotify respondió ${response.status}: ${await response.text()}`
            );
        }

        updatePlayingSong(id);
        console.log("Reproduciendo:", uri);

    } catch (error) {
        console.error("Error al reproducir:", error);
    }
}

let clickTimer;
// Detectar clicks en las tarjetas.
document.addEventListener("click", (event) => {
    const button = event.target.closest(".song-card");

    if (!button) return;

    clearTimeout(clickTimer);

    clickTimer = setTimeout(() => {
        const trackId = button.dataset.id;
        const type = button.dataset.type;

        if (!trackId) {
            console.error("La tarjeta no contiene un ID de canción");
            return;
        }
        console.log("spotify:" + type + ":" + trackId);
        playTrack(trackId, type);
    }, 350);
});

document.addEventListener("dblclick", async (event) => {
    card = event.target.closest(".song-card");
    clearTimeout(clickTimer);

    htmx.ajax("POST", "/grid/0", {
        values: {
            id: card.dataset.id
        },
        target: "#card-grid-container",
        swap: "outerHTML"
    });
});

async function updatePlayingSong(trackId) {
    // Quitamos el estado anterior.
    document.querySelectorAll(".song-card.playing")
        .forEach(card => {
            card.classList.remove("playing");
        });

    // Buscamos la tarjeta de la canción actual.
    const currentCard = document.querySelector(
        `.song-card[data-id="${trackId}"]`
    );

    // Aplicamos el borde verde.
    if (currentCard) {
        currentCard.classList.add("playing");
    }
}