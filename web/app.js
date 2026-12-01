"use strict";

const form = document.querySelector("#search-form");
const idInput = document.querySelector("#pokemon-id");
const searchButton = document.querySelector("#search-button");
const statusBadge = document.querySelector("#result-status");
const errorMessage = document.querySelector("#error-message");
const placeholder = document.querySelector("#placeholder");
const card = document.querySelector("#pokemon-card");
const quickPicks = document.querySelectorAll(".quick-picks button");
const statLabels = {
  hp: "HP", attack: "Attack", defense: "Defense",
  "special-attack": "Sp. Atk", "special-defense": "Sp. Def", speed: "Speed"
};
let activeRequest = null;

function displayName(name) {
  return name.split("-").map(part => part.charAt(0).toUpperCase() + part.slice(1)).join(" ");
}

function showError(message) {
  card.hidden = true;
  placeholder.hidden = false;
  errorMessage.textContent = message;
  errorMessage.hidden = false;
  statusBadge.textContent = "SCAN FAILED";
}

function renderPokemon(data) {
  const name = displayName(data.name);
  const number = `#${String(data.id).padStart(3, "0")}`;
  const types = Array.isArray(data.types) ? data.types : [];
  const mainType = types[0] || "unknown";

  card.dataset.type = mainType;
  document.querySelector("#art-id").textContent = number;
  document.querySelector("#pokemon-number").textContent = number;
  document.querySelector("#pokemon-name").textContent = name;
  document.querySelector("#pokemon-height").textContent = `${data.height_m.toFixed(1)} m`;
  document.querySelector("#pokemon-weight").textContent = `${data.weight_kg.toFixed(1)} kg`;

  const typeContainer = document.querySelector("#pokemon-types");
  typeContainer.replaceChildren();
  types.forEach(type => {
    const badge = document.createElement("span");
    badge.className = `type type--${type}`;
    badge.textContent = type;
    typeContainer.appendChild(badge);
  });

  const typeDescription = types.length ? `${types.join(" / ")} type` : "unclassified";
  document.querySelector("#pokemon-description").textContent =
    `${name} is a ${typeDescription} Pokémon. It stands ${data.height_m.toFixed(1)} metres tall and weighs ${data.weight_kg.toFixed(1)} kilograms.`;

  const artwork = document.querySelector("#pokemon-image");
  const missingArt = document.querySelector("#image-missing");
  artwork.hidden = !data.image_url;
  missingArt.hidden = Boolean(data.image_url);
  artwork.onload = () => { missingArt.hidden = true; artwork.hidden = false; };
  artwork.onerror = () => { artwork.hidden = true; missingArt.hidden = false; };
  artwork.alt = `Official artwork of ${name}`;
  if (data.image_url) artwork.src = data.image_url;
  else artwork.removeAttribute("src");

  const statsContainer = document.querySelector("#pokemon-stats");
  statsContainer.replaceChildren();
  (data.stats || []).forEach(item => {
    const row = document.createElement("div");
    row.className = "stat-row";
    const label = document.createElement("span");
    label.className = "stat-label";
    label.textContent = statLabels[item.name] || displayName(item.name);
    const value = document.createElement("strong");
    value.className = "stat-value";
    value.textContent = item.value;
    const track = document.createElement("div");
    track.className = "stat-track";
    track.setAttribute("role", "meter");
    track.setAttribute("aria-label", `${label.textContent} base stat`);
    track.setAttribute("aria-valuemin", "0");
    track.setAttribute("aria-valuemax", "255");
    track.setAttribute("aria-valuenow", String(Math.max(0, Math.min(255, item.value))));
    const fill = document.createElement("div");
    fill.className = "stat-fill";
    fill.style.width = `${Math.max(0, Math.min(100, item.value / 255 * 100))}%`;
    track.appendChild(fill);
    row.append(label, value, track);
    statsContainer.appendChild(row);
  });

  errorMessage.hidden = true;
  placeholder.hidden = true;
  card.hidden = false;
  statusBadge.textContent = "SCAN COMPLETE ✓";
}

async function lookupPokemon(rawID) {
  // Cancel earlier lookups, including when the new input is invalid.
  if (activeRequest) {
    activeRequest.abort();
    activeRequest = null;
    searchButton.disabled = false;
    searchButton.firstChild.textContent = "Find Pokémon ";
  }
  // Number inputs can accept values like 1e2; explicitly require integer digits.
  const text = String(rawID).trim();
  const id = Number(text);
  if (!/^\d+$/.test(text) || !Number.isSafeInteger(id) || id < 1) {
    showError("Please enter a positive whole number, such as 25.");
    idInput.focus();
    return;
  }

  const controller = new AbortController();
  activeRequest = controller;
  searchButton.disabled = true;
  searchButton.firstChild.textContent = "Searching… ";
  statusBadge.textContent = "SCANNING…";
  errorMessage.hidden = true;
  quickPicks.forEach(button => button.setAttribute("aria-pressed", String(Number(button.dataset.id) === id)));

  try {
    const response = await fetch(`/api/pokemon/${id}`, { signal: controller.signal });
    const data = await response.json();
    if (!response.ok) throw new Error(data.error || "Unable to retrieve this Pokémon.");
    if (activeRequest !== controller) return;
    renderPokemon(data);
  } catch (error) {
    if (error.name !== "AbortError" && activeRequest === controller) {
      showError(error.message || "Could not connect. Please try again.");
    }
  } finally {
    if (activeRequest === controller) {
      activeRequest = null;
      searchButton.disabled = false;
      searchButton.firstChild.textContent = "Find Pokémon ";
    }
  }
}

form.addEventListener("submit", event => {
  event.preventDefault();
  lookupPokemon(idInput.value);
});
quickPicks.forEach(button => button.addEventListener("click", () => {
  idInput.value = button.dataset.id;
  lookupPokemon(button.dataset.id);
}));
