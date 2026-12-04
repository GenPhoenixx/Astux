// Synchronisation P2P (défi « Débranchez le serveur ! ») : un document Yjs par
// mission, partagé de navigateur à navigateur.
//
// - Entre deux appareils : WebRTC (y-webrtc). Le serveur Go ne fait que la
//   mise en relation (/signal) : aucune donnée saisie ne passe par lui.
// - Entre deux onglets du même navigateur : BroadcastChannel (fourni par y-webrtc).
// - Sur chaque appareil : copie complète dans IndexedDB (y-indexeddb), donc
//   l'historique survit au rechargement et l'appli fonctionne hors ligne.
//
// Le code mission sert de mot de passe : y-webrtc chiffre la signalisation et
// les messages entre onglets (AES-GCM, clé dérivée du code), et la salle vue
// par le serveur est une empreinte du code, pas le code lui-même.
//
// Mémoire : les bibliothèques sont chargées par import() à la première
// connexion (l'écran de choix du rôle n'en a pas besoin), les messages sont
// tronqués aux 100 derniers et l'état exposé aux vues est en $state.raw
// (copies figées, sans proxy profond).
//
// Fichier en .svelte.js : Svelte 5 l'impose pour une rune hors composant.

export const MISSION_DEFAUT = 'namib';
export const MAX_MESSAGES = 100;
export const MAX_TEXTE = 500;
export const ROLES = ['explorateur', 'qg'];

// Serveur STUN public (découverte de l'adresse publique, aucune donnée ne
// transite par lui). Sans relais TURN : si le réseau bloque l'UDP, pas de lien
// direct (voir P2P.md, limites).
const ICE = [{ urls: 'stun:stun.l.google.com:19302' }];

// Code mission : minuscules, chiffres et tirets, 32 caractères au plus.
export function normaliserCode(s) {
  return String(s ?? '').trim().toLowerCase().replace(/[^a-z0-9-]/g, '').slice(0, 32);
}

// ?mission=… dans l'URL, sinon le dernier code utilisé, sinon « namib ».
export function codeInitial() {
  return (
    normaliserCode(new URLSearchParams(location.search).get('mission')) ||
    normaliserCode(localStorage.getItem('mission')) ||
    MISSION_DEFAUT
  );
}

class EtatP2P {
  code = $state(null); // mission rejointe (null : déconnecté)
  role = $state(null); // 'explorateur' | 'qg'
  chiffre = $state(false); // signalisation chiffrée (contexte sécurisé)
  pret = $state(false); // copie IndexedDB chargée
  signal = $state(false); // connecté au serveur de mise en relation
  // Autres appareils présents : { id, role, actif, lien: 'direct' | 'onglet' | 'relais' }
  pairs = $state.raw([]);
  // Copie lisible des derniers messages : { id, de, texte, t } (t en s Unix)
  messages = $state.raw([]);
}

export const p2p = new EtatP2P();

let session = null;
let numero = 0; // compteur des messages envoyés depuis ce chargement

// Rejoint la salle de la mission `code` avec le rôle `role`. Idempotent : même
// code, on ne change que le rôle annoncé aux autres pairs.
export async function rejoindre(code, role) {
  code = normaliserCode(code) || MISSION_DEFAUT;
  localStorage.setItem('mission', code);
  if (session?.code === code) {
    annoncerRole(role);
    return;
  }
  quitter();
  const s = (session = { code, fermer: [] });
  p2p.code = code;
  p2p.role = role;

  const [Y, { WebrtcProvider }, { IndexeddbPersistence }, salle] = await Promise.all([
    import('yjs'),
    import('y-webrtc'),
    import('y-indexeddb'),
    nomDeSalle(code),
  ]);
  if (session !== s) return; // quitté pendant le chargement

  const doc = new Y.Doc();
  const messages = doc.getArray('messages');
  const persistance = new IndexeddbPersistence(salle.nom, doc);
  const provider = new WebrtcProvider(salle.nom, doc, {
    signaling: [`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/signal`],
    password: salle.motDePasse,
    maxConns: 8, // borne le nombre de RTCPeerConnection (mémoire)
    peerOpts: { config: { iceServers: ICE } },
  });
  Object.assign(s, { doc, messages, provider, persistance });
  p2p.chiffre = salle.motDePasse !== null;

  // Messages : copie figée à chaque changement (local, pair ou IndexedDB).
  const lireMessages = () => (p2p.messages = filtrerMessages(messages.toArray()));
  messages.observe(lireMessages);
  lireMessages();
  persistance.whenSynced.then(() => {
    if (session === s) p2p.pret = true;
  });

  // Présence : chaque appareil annonce son rôle et l'identifiant y-webrtc
  // qui permet de savoir par quel lien on le voit.
  const aw = provider.awareness;
  const majPairs = () => (p2p.pairs = listerPairs(provider));
  aw.on('change', majPairs);
  aw.on('update', majPairs); // aussi les renouvellements (toutes les 15 s)
  provider.on('peers', majPairs);
  annoncerRole(p2p.role); // le rôle a pu changer pendant le chargement
  provider.key.then(() => {
    if (session === s) aw.setLocalStateField('peer', provider.room.peerId);
  });

  const activite = () => aw.setLocalStateField('actif', document.visibilityState === 'visible');
  document.addEventListener('visibilitychange', activite);
  s.fermer.push(() => document.removeEventListener('visibilitychange', activite));

  // État du lien avec le serveur de mise en relation (connexion partagée par URL).
  for (const conn of provider.signalingConns) {
    const maj = () => (p2p.signal = provider.signalingConns.some((c) => c.connected));
    conn.on('connect', maj);
    conn.on('disconnect', maj);
    s.fermer.push(() => {
      conn.off('connect', maj);
      conn.off('disconnect', maj);
    });
    maj();
  }
}

// Ferme la salle : WebRTC, signalisation, IndexedDB (les données restent sur
// l'appareil) et awareness sont détruits avec le document.
export function quitter() {
  const s = session;
  session = null;
  if (!s) return;
  s.fermer.forEach((f) => f());
  s.provider?.disconnect(); // ferme aussi la WebSocket de signalisation si plus personne ne s'en sert
  s.doc?.destroy();
  Object.assign(p2p, { code: null, role: null, chiffre: false, pret: false, signal: false, pairs: [], messages: [] });
}

// Ajoute un message signé du rôle courant ; renvoie false s'il est vide ou si
// la salle n'est pas encore ouverte.
export function envoyer(texte) {
  texte = String(texte ?? '').trim().slice(0, MAX_TEXTE);
  if (!texte || !session?.messages) return false;
  const { doc, messages } = session;
  // clientID : tiré au hasard pour chaque Y.Doc (donc à chaque chargement) ;
  // le compteur départage les messages d'un même appareil.
  const id = `${doc.clientID.toString(36)}-${(++numero).toString(36)}`;
  doc.transact(() => {
    messages.push([{ id, de: p2p.role, texte, t: Math.floor(Date.now() / 1000) }]);
    const surplus = messages.length - MAX_MESSAGES;
    if (surplus > 0) messages.delete(0, surplus);
  });
  return true;
}

function annoncerRole(role) {
  p2p.role = role;
  session?.provider?.awareness.setLocalStateField('role', role);
  session?.provider?.awareness.setLocalStateField('actif', document.visibilityState === 'visible');
}

// Messages valides, sans doublon d'identifiant (la vue les utilise comme clés).
function filtrerMessages(brut) {
  const vus = new Set();
  return brut.map(lireMessage).filter((m) => m && !vus.has(m.id) && vus.add(m.id));
}

// Un pair est de confiance (même code mission) mais ses données restent des
// données : on ne garde que les champs attendus, bornés.
function lireMessage(m) {
  if (!m || typeof m.texte !== 'string' || !ROLES.includes(m.de)) return null;
  return Object.freeze({
    id: String(m.id).slice(0, 40),
    de: m.de,
    texte: m.texte.slice(0, MAX_TEXTE),
    t: Number.isFinite(m.t) ? m.t : 0,
  });
}

function listerPairs(provider) {
  const room = provider.room;
  const moi = provider.doc.clientID;
  const pairs = [];
  provider.awareness.getStates().forEach((etat, id) => {
    if (id === moi || !ROLES.includes(etat.role)) return;
    let lien = 'relais'; // vu à travers un autre pair
    if (room?.webrtcConns.get(etat.peer)?.connected) lien = 'direct';
    else if (room?.bcConns.has(etat.peer)) lien = 'onglet';
    pairs.push(Object.freeze({ id, role: etat.role, actif: etat.actif !== false, lien }));
  });
  return pairs;
}

// Salle « namib-<empreinte> » + mot de passe = code. Hors contexte sécurisé
// (http autre que localhost), crypto.subtle n'existe pas : salle en clair et
// pas de chiffrement (cas du développement sur réseau local uniquement).
async function nomDeSalle(code) {
  if (!globalThis.crypto?.subtle) {
    console.warn('P2P : contexte non sécurisé, signalisation non chiffrée');
    return { nom: `namib-clair-${code}`, motDePasse: null };
  }
  const h = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(`astux/${code}`));
  const hex = Array.from(new Uint8Array(h).slice(0, 12), (o) => o.toString(16).padStart(2, '0')).join('');
  return { nom: `namib-${hex}`, motDePasse: code };
}
