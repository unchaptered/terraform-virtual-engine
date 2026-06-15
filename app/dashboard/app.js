const grid = document.querySelector('#resource-grid');
const status = document.querySelector('#status');
const resourceCount = document.querySelector('#resource-count');
const providerCount = document.querySelector('#provider-count');
const reloadButton = document.querySelector('#reload-button');

async function loadResources() {
  status.textContent = 'Loading resources...';
  grid.innerHTML = '';

  try {
    const response = await fetch('/resources.json', { cache: 'no-store' });
    if (!response.ok) {
      throw new Error(`resources.json returned ${response.status}`);
    }

    const document = await response.json();
    const resources = Array.isArray(document.resources) ? document.resources : [];
    renderResources(resources);
  } catch (error) {
    resourceCount.textContent = '0';
    providerCount.textContent = '0';
    status.textContent = `Failed to load resources: ${error.message}`;
  }
}

function renderResources(resources) {
  resourceCount.textContent = String(resources.length);
  providerCount.textContent = String(new Set(resources.map((resource) => resource.provider)).size);

  if (resources.length === 0) {
    status.textContent = 'No resources found.';
    return;
  }

  status.textContent = '';
  grid.replaceChildren(...resources.map(createResourceCard));
}

function createResourceCard(resource) {
  const card = document.createElement('article');
  card.className = 'resource-card';

  const provider = document.createElement('p');
  provider.className = 'provider';
  provider.textContent = resource.provider || 'unknown';

  const title = document.createElement('h3');
  title.textContent = resource.address || `${resource.type}.${resource.name}`;

  const type = document.createElement('p');
  type.className = 'meta';
  type.textContent = `type: ${resource.type || '-'}`;

  const name = document.createElement('p');
  name.className = 'meta';
  name.textContent = `name: ${resource.name || '-'}`;

  card.append(provider, title, type, name);
  return card;
}

reloadButton.addEventListener('click', loadResources);
loadResources();
