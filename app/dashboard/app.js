const topologyRoot = document.querySelector('#topology-root');
const grid = document.querySelector('#resource-grid');
const status = document.querySelector('#status');
const resourceCount = document.querySelector('#resource-count');
const providerCount = document.querySelector('#provider-count');
const networkCount = document.querySelector('#network-count');
const subnetCount = document.querySelector('#subnet-count');
const sourcePath = document.querySelector('#source-path');
const reloadButton = document.querySelector('#reload-button');

let currentResources = [];
let focusedAddress = '';

async function loadResources() {
  status.textContent = 'Loading resources...';
  topologyRoot.innerHTML = '';
  grid.innerHTML = '';

  try {
    const metadata = await loadMetadata();
    const response = await fetch('/resources.json', { cache: 'no-store' });
    if (!response.ok) {
      throw new Error(`resources.json returned ${response.status}`);
    }

    const document = await response.json();
    currentResources = Array.isArray(document.resources) ? document.resources : [];
    sourcePath.textContent = sourceLabel(document.sourcePath, metadata.resourcesPath);
    focusedAddress = currentResources[0]?.address ?? '';
    render(currentResources);
  } catch (error) {
    currentResources = [];
    resourceCount.textContent = '0';
    providerCount.textContent = '0';
    networkCount.textContent = '0';
    subnetCount.textContent = '0';
    sourcePath.textContent = 'Source: unavailable';
    topologyRoot.innerHTML = '<p class="empty-note">No topology data.</p>';
    status.textContent = `Failed to load resources: ${error.message}`;
  }
}

async function loadMetadata() {
  try {
    const response = await fetch('/metadata.json', { cache: 'no-store' });
    if (!response.ok) return {};
    return await response.json();
  } catch {
    return {};
  }
}

function sourceLabel(terraformPath, resourcesPath) {
  const parts = [];
  if (terraformPath) {
    parts.push(`Terraform: ${compactHomePath(terraformPath)}`);
  } else {
    parts.push('Terraform: unknown');
  }
  if (resourcesPath) {
    parts.push(`JSON: ${compactHomePath(resourcesPath)}`);
  }
  return parts.join(' · ');
}

function compactHomePath(path) {
  return String(path).replace(/^\/Users\/[^/]+/, '~');
}

function render(resources) {
  const topology = buildTopology(resources);

  resourceCount.textContent = String(resources.length);
  providerCount.textContent = String(topology.providers.length);
  networkCount.textContent = String(topology.networkCount);
  subnetCount.textContent = String(topology.subnetCount);

  if (resources.length === 0) {
    topologyRoot.innerHTML = '<p class="empty-note">No resources found.</p>';
    status.textContent = 'No resources found.';
    return;
  }

  topologyRoot.replaceChildren(...topology.providers.map(renderProvider));
  grid.replaceChildren(...resources.map(createResourceCard));
  status.textContent = 'Boundary-first view: 리소스를 Provider / Region / Network / Subnet 영역 안에 배치합니다.';
}

function buildTopology(resources) {
  const byAddress = new Map(resources.map((resource) => [resource.address, resource]));
  const incoming = buildIncomingMap(resources);
  const providers = new Map();
  let networkCount = 0;
  let subnetCount = 0;

  resources.forEach((resource) => {
    const providerName = resource.provider || 'unknown';
    if (!providers.has(providerName)) {
      providers.set(providerName, {
        name: providerName,
        regions: new Map(),
      });
    }

    const provider = providers.get(providerName);
    const regionName = inferRegion(resource);
    if (!provider.regions.has(regionName)) {
      provider.regions.set(regionName, {
        name: regionName,
        networks: new Map(),
        global: [],
        unplaced: [],
      });
    }

    const region = provider.regions.get(regionName);
    const role = semanticRole(resource);
    const networkAddress = findRelatedAddress(resource, byAddress, isNetworkResource) || findDependentRelatedAddress(resource, byAddress, incoming, isNetworkResource);
    const subnetAddress = findRelatedAddress(resource, byAddress, isSubnetResource) || findDependentRelatedAddress(resource, byAddress, incoming, isSubnetResource);

    if (role === 'network') {
      const network = ensureNetwork(region, resource.address, resource);
      networkCount += 1;
      return;
    }

    if (role === 'subnet') {
      const parentAddress = networkAddress || 'unassigned-network';
      const network = ensureNetwork(region, parentAddress, byAddress.get(parentAddress));
      ensureSubnet(network, resource.address, resource);
      subnetCount += 1;
      return;
    }

    if (subnetAddress) {
      const subnetResource = byAddress.get(subnetAddress);
      const parentAddress = findRelatedAddress(subnetResource, byAddress, isNetworkResource) || 'unassigned-network';
      const network = ensureNetwork(region, parentAddress, byAddress.get(parentAddress));
      const subnet = ensureSubnet(network, subnetAddress, subnetResource);
      subnet.resources.push(resource);
      return;
    }

    if (networkAddress) {
      const network = ensureNetwork(region, networkAddress, byAddress.get(networkAddress));
      network.resources.push(resource);
      return;
    }

    if (role === 'global' || role === 'managed') {
      region.global.push(resource);
      return;
    }

    region.unplaced.push(resource);
  });

  return {
    providers: [...providers.values()].map((provider) => ({
      ...provider,
      regions: [...provider.regions.values()].map((region) => ({
        ...region,
        networks: [...region.networks.values()].sort(compareByLabel),
        global: region.global.sort(compareResources),
        unplaced: region.unplaced.sort(compareResources),
      })),
    })),
    networkCount,
    subnetCount,
  };
}

function buildIncomingMap(resources) {
  const incoming = new Map(resources.map((resource) => [resource.address, []]));
  resources.forEach((resource) => {
    dependencyList(resource).forEach((dependency) => {
      if (incoming.has(dependency)) {
        incoming.get(dependency).push(resource.address);
      }
    });
  });
  return incoming;
}

function ensureNetwork(region, address, resource) {
  if (!region.networks.has(address)) {
    region.networks.set(address, {
      id: address,
      label: resource?.address ?? 'Unassigned Network',
      resource,
      subnets: new Map(),
      resources: [],
    });
  }
  return region.networks.get(address);
}

function ensureSubnet(network, address, resource) {
  if (!network.subnets.has(address)) {
    network.subnets.set(address, {
      id: address,
      label: resource?.address ?? 'Unassigned Subnet / Zone',
      resource,
      resources: [],
    });
  }
  return network.subnets.get(address);
}

function renderProvider(provider) {
  const section = createBoundary('provider-boundary', 'Provider / Cloud', provider.name.toUpperCase());
  provider.regions.forEach((region) => section.append(renderRegion(region)));
  return section;
}

function renderRegion(region) {
  const section = createBoundary('region-boundary', 'Region', region.name);
  const networkWrap = document.createElement('div');
  networkWrap.className = 'network-grid';
  region.networks.forEach((network) => networkWrap.append(renderNetwork(network)));
  section.append(networkWrap);

  if (region.global.length > 0) {
    section.append(renderResourceShelf('Global / Managed Services', region.global));
  }
  if (region.unplaced.length > 0) {
    section.append(renderResourceShelf('Unplaced Resources', region.unplaced));
  }
  return section;
}

function renderNetwork(network) {
  const section = createBoundary('network-boundary', 'Network / VPC', network.label);

  const subnetWrap = document.createElement('div');
  subnetWrap.className = 'subnet-grid';
  [...network.subnets.values()].sort(compareByLabel).forEach((subnet) => subnetWrap.append(renderSubnet(subnet)));
  section.append(subnetWrap);

  if (network.resources.length > 0) {
    section.append(renderResourceShelf('Network-level Resources', network.resources));
  }

  return section;
}

function renderSubnet(subnet) {
  const section = createBoundary('subnet-boundary', 'Subnet / Zone', subnet.label);

  const resources = document.createElement('div');
  resources.className = 'contained-resources';
  if (subnet.resources.length === 0) {
    resources.innerHTML = '<p class="empty-note">No child resources</p>';
  } else {
    subnet.resources.sort(compareResources).forEach((resource) => resources.append(createTopologyResource(resource)));
  }
  section.append(resources);
  return section;
}

function renderResourceShelf(title, resources) {
  const shelf = document.createElement('section');
  shelf.className = 'resource-shelf';
  shelf.innerHTML = `<h3>${escapeHtml(title)}</h3>`;
  const list = document.createElement('div');
  list.className = 'contained-resources shelf-grid';
  resources.forEach((resource) => list.append(createTopologyResource(resource)));
  shelf.append(list);
  return shelf;
}

function createBoundary(className, kicker, title) {
  const section = document.createElement('section');
  section.className = `boundary ${className}`;
  section.innerHTML = `
    <header class="boundary-header">
      <span>${escapeHtml(kicker)}</span>
      <strong>${escapeHtml(title)}</strong>
    </header>
  `;
  return section;
}

function createTopologyResource(resource, extraClass = '') {
  const button = document.createElement('button');
  button.type = 'button';
  button.className = ['topology-resource', extraClass, resource.address === focusedAddress ? 'is-focused' : ''].filter(Boolean).join(' ');
  button.title = `${resource.address} (${resource.type})`;
  button.addEventListener('click', () => {
    focusedAddress = resource.address;
    render(currentResources);
  });

  button.innerHTML = `<strong>${escapeHtml(resource.address)}</strong>`;
  return button;
}

function createResourceCard(resource) {
  const card = document.createElement('button');
  card.type = 'button';
  card.className = resource.address === focusedAddress ? 'resource-card is-selected' : 'resource-card';
  card.addEventListener('click', () => {
    focusedAddress = resource.address;
    render(currentResources);
  });

  card.innerHTML = `
    <h3>${escapeHtml(resource.address)}</h3>
    <p class="meta">${escapeHtml(resource.type || '-')}</p>
  `;
  return card;
}

function findRelatedAddress(resource, byAddress, predicate) {
  if (!resource) return '';
  return dependencyList(resource).find((address) => {
    const candidate = byAddress.get(address);
    return candidate && predicate(candidate);
  }) ?? '';
}

function findDependentRelatedAddress(resource, byAddress, incoming, predicate) {
  if (!resource) return '';
  const dependents = incoming.get(resource.address) ?? [];

  for (const dependentAddress of dependents) {
    const dependent = byAddress.get(dependentAddress);
    if (!dependent) continue;
    if (predicate(dependent)) return dependent.address;

    const relatedAddress = findRelatedAddress(dependent, byAddress, predicate);
    if (relatedAddress) return relatedAddress;
  }

  return '';
}

function semanticRole(resource) {
  const type = resource.type || '';
  const normalized = type.toLowerCase();

  if (isNetworkResource(resource)) return 'network';
  if (isSubnetResource(resource)) return 'subnet';
  if (containsAny(normalized, ['route_table', 'route', 'gateway', 'nat', 'firewall', 'security_group', 'network_acl'])) return 'networking';
  if (containsAny(normalized, ['instance', 'server', 'compute', 'ecs_', 'kubernetes', 'container', 'function', 'lambda', 'vm'])) return 'compute';
  if (containsAny(normalized, ['database', 'db_', 'rds', 'sql', 'postgres', 'mysql', 'redis', 'cache', 'dynamodb'])) return 'database';
  if (containsAny(normalized, ['bucket', 'storage', 'blob', 'object'])) return 'storage';
  if (containsAny(normalized, ['iam', 'role', 'policy', 'identity', 'kms', 'secret'])) return 'global';
  if (containsAny(normalized, ['cloudfront', 'cdn', 'dns', 'route53', 'monitor', 'log', 'alarm'])) return 'managed';

  return 'resource';
}

function isNetworkResource(resource) {
  const type = resource.type?.toLowerCase() ?? '';
  return type.endsWith('_vpc') || type.includes('virtual_network') || type.endsWith('_network') || type.endsWith('_vnet');
}

function isSubnetResource(resource) {
  const type = resource.type?.toLowerCase() ?? '';
  return type.endsWith('_subnet') || type.includes('subnetwork');
}

function inferRegion() {
  return 'Region: inferred / default';
}

function containsAny(value, needles) {
  return needles.some((needle) => value.includes(needle));
}

function labelForRole(role) {
  return {
    network: 'Network',
    subnet: 'Subnet',
    networking: 'Networking',
    compute: 'Compute',
    database: 'Database',
    storage: 'Storage',
    global: 'Global',
    managed: 'Managed',
    resource: 'Resource',
  }[role] ?? 'Resource';
}

function dependencyList(resource) {
  return Array.isArray(resource.dependsOn) ? resource.dependsOn : [];
}

function compareResources(a, b) {
  return a.address.localeCompare(b.address);
}

function compareByLabel(a, b) {
  return a.label.localeCompare(b.label);
}

function escapeHtml(value) {
  return String(value)
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#039;');
}

reloadButton.addEventListener('click', loadResources);
loadResources();
