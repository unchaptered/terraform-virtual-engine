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
let currentRegion = '';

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
    currentRegion = document.region || '';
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
  requestAnimationFrame(drawTopologyConnections);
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
      label: resource ? boundaryDisplayLabel(resource, 'VPC') : 'Unassigned Network',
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
      label: resource ? boundaryDisplayLabel(resource, 'Subnet') : 'Unassigned Subnet',
      resource,
      resources: [],
    });
  }
  return network.subnets.get(address);
}

function renderProvider(provider) {
  const section = createBoundary('provider-boundary', provider.name.toUpperCase(), 'Provider / Cloud');
  provider.regions.forEach((region) => section.append(renderRegion(region)));
  return section;
}

function renderRegion(region) {
  const section = createBoundary('region-boundary', region.name, 'Region');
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
  const section = createBoundary('network-boundary', network.label, 'Network / VPC');
  section.dataset.networkId = network.id;

  const subnetWrap = document.createElement('div');
  subnetWrap.className = 'subnet-grid';
  [...network.subnets.values()].sort(compareByLabel).forEach((subnet) => subnetWrap.append(renderSubnet(subnet)));
  section.append(subnetWrap);

  if (network.resources.length > 0) {
    section.append(renderLooseResources(network.resources));
  }

  section._topologyConnections = networkConnections(network);
  section.append(createConnectionOverlay());

  return section;
}

function renderSubnet(subnet) {
  const section = createBoundary('subnet-boundary', subnet.label, 'Subnet', subnetInlineMeta(subnet));
  if (subnet.resource?.address) section.dataset.resourceAddress = subnet.resource.address;

  const resources = document.createElement('div');
  resources.className = 'contained-resources';
  const visibleResources = subnet.resources.filter(isVisibleSubnetResource).sort(compareTopologyPlacement);
  if (visibleResources.length === 0) {
    resources.innerHTML = '<p class="empty-note">No workload resources</p>';
  } else {
    visibleResources.forEach((resource) => resources.append(createTopologyResource(resource)));
  }
  section.append(resources);
  return section;
}

function networkConnections(network) {
  return [...network.subnets.values()]
    .map((subnet) => {
      const routeTable = routeTableForSubnet(subnet);
      const defaultRoute = routeTable?.metadata?.defaultRoute ?? '';
      const targetAddress = routeTargetAddress(defaultRoute);
      if (!targetAddress) return null;
      return {
        sourceAddress: subnet.resource?.address,
        targetAddress,
      };
    })
    .filter((connection) => connection?.sourceAddress && connection?.targetAddress);
}

function createConnectionOverlay() {
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  svg.classList.add('connection-overlay');
  svg.setAttribute('aria-hidden', 'true');
  return svg;
}

function drawTopologyConnections() {
  document.querySelectorAll('.network-boundary').forEach((networkElement) => {
    const svg = networkElement.querySelector(':scope > .connection-overlay');
    if (!svg) return;

    svg.replaceChildren();
    const bounds = networkElement.getBoundingClientRect();
    svg.setAttribute('viewBox', `0 0 ${bounds.width} ${bounds.height}`);
    svg.setAttribute('width', String(bounds.width));
    svg.setAttribute('height', String(bounds.height));

    (networkElement._topologyConnections ?? []).forEach((connection) => {
      const source = elementForResourceAddress(networkElement, connection.sourceAddress);
      const target = elementForResourceAddress(networkElement, connection.targetAddress);
      if (!source || !target) return;
      svg.append(createConnectionPath(bounds, source.getBoundingClientRect(), target.getBoundingClientRect()));
    });
  });
}

function elementForResourceAddress(scope, address) {
  return [...scope.querySelectorAll('[data-resource-address]')].find((element) => element.dataset.resourceAddress === address) ?? null;
}

function createConnectionPath(containerRect, sourceRect, targetRect) {
  const sourcePoint = edgePoint(containerRect, sourceRect, targetRect);
  const targetPoint = edgePoint(containerRect, targetRect, sourceRect);
  const midY = elbowY(sourcePoint, targetPoint);
  const group = document.createElementNS('http://www.w3.org/2000/svg', 'g');
  const path = document.createElementNS('http://www.w3.org/2000/svg', 'path');
  path.setAttribute('d', `M ${sourcePoint.x} ${sourcePoint.y} L ${sourcePoint.x} ${midY} L ${targetPoint.x} ${midY} L ${targetPoint.x} ${targetPoint.y}`);
  path.setAttribute('class', 'topology-link');
  group.append(path, createEndpointCircle(sourcePoint), createEndpointCircle(targetPoint));
  return group;
}

function elbowY(sourcePoint, targetPoint) {
  if (Math.abs(sourcePoint.y - targetPoint.y) < 48) {
    return Math.min(sourcePoint.y, targetPoint.y) - 18;
  }
  return (sourcePoint.y + targetPoint.y) / 2;
}

function createEndpointCircle(point) {
  const circle = document.createElementNS('http://www.w3.org/2000/svg', 'circle');
  circle.setAttribute('cx', String(point.x));
  circle.setAttribute('cy', String(point.y));
  circle.setAttribute('r', '3');
  circle.setAttribute('class', 'topology-link-endpoint');
  return circle;
}

function edgePoint(containerRect, fromRect, toRect) {
  const fromCenter = rectCenter(containerRect, fromRect);
  const toCenter = rectCenter(containerRect, toRect);
  if (toCenter.y > fromRect.bottom - containerRect.top) {
    return {
      x: fromCenter.x,
      y: fromRect.bottom - containerRect.top,
    };
  }
  if (toCenter.y < fromRect.top - containerRect.top) {
    return {
      x: fromCenter.x,
      y: fromRect.top - containerRect.top,
    };
  }
  return {
    x: toCenter.x >= fromCenter.x ? fromRect.right - containerRect.left : fromRect.left - containerRect.left,
    y: fromCenter.y,
  };
}

function rectCenter(containerRect, rect) {
  return {
    x: rect.left - containerRect.left + rect.width / 2,
    y: rect.top - containerRect.top + rect.height / 2,
  };
}

function routeTargetAddress(route) {
  return route.split('->')[1]?.trim() ?? '';
}

function subnetInlineMeta(subnet) {
  const metadata = subnet.resource?.metadata ?? {};
  const routeTable = routeTableForSubnet(subnet);
  const defaultRoute = routeTable?.metadata?.defaultRoute ?? 'none';
  const tier = subnetTier(metadata, defaultRoute);
  return [metadata.cidrBlock, metadata.availabilityZone, tier].filter(Boolean).join(' · ');
}

function routeTableForSubnet(subnet) {
  return subnet.resources.find((resource) => resource.type === 'aws_route_table') ?? null;
}

function subnetTier(metadata, defaultRoute) {
  if (defaultRoute.includes('internet_gateway')) return 'Public';
  if (defaultRoute.includes('nat_gateway')) return 'Private';
  if (metadata.mapPublicIpOnLaunch === 'true') return 'Public';
  return 'Isolated';
}

function isVisibleSubnetResource(resource) {
  return !['aws_route_table_association', 'aws_route_table', 'aws_subnet'].includes(resource.type);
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

function renderLooseResources(resources) {
  const list = document.createElement('div');
  list.className = 'loose-resources';
  resources.sort(compareTopologyPlacement).forEach((resource) => list.append(createTopologyResource(resource)));
  return list;
}

function createBoundary(className, title, context, subtitle = '') {
  const section = document.createElement('section');
  section.className = `boundary ${className}`;
  section.title = context;
  section.innerHTML = `
    <header class="boundary-header">
      <strong>${escapeHtml(title)}</strong>
      ${subtitle ? `<small>${escapeHtml(subtitle)}</small>` : ''}
    </header>
  `;
  return section;
}

function createTopologyResource(resource, extraClass = '') {
  const button = document.createElement('button');
  button.type = 'button';
  button.className = ['topology-resource', extraClass, resource.address === focusedAddress ? 'is-focused' : ''].filter(Boolean).join(' ');
  button.dataset.resourceAddress = resource.address;
  button.title = `${resource.address} (${resource.type})`;
  button.addEventListener('click', () => {
    focusedAddress = resource.address;
    render(currentResources);
  });

  button.innerHTML = `
    <span>${escapeHtml(resourceIconLabel(resource))}</span>
    <strong>${escapeHtml(displayName(resource))}</strong>
  `;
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
    <h3>${escapeHtml(displayName(resource))}</h3>
    <p class="meta">${escapeHtml(resource.type || '-')}</p>
  `;
  return card;
}

function boundaryDisplayLabel(resource, concept) {
  return `${concept} "${displayName(resource)}"`;
}

function displayName(resource) {
  if (!resource) return '';
  return resource.metadata?.nameTag || resource.name || resource.id || resource.address;
}

function resourceIconLabel(resource) {
  const type = resource.type || '';
  if (type.includes('internet_gateway')) return 'IGW';
  if (type.includes('nat_gateway')) return 'NAT';
  if (type.includes('eip')) return 'EIP';
  if (type.includes('load_balancer') || type.includes('_lb')) return 'LB';
  if (type.includes('instance')) return 'EC2';
  return 'RES';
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
  return currentRegion || 'Region: inferred / default';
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

function compareTopologyPlacement(a, b) {
  return topologyPlacementRank(a) - topologyPlacementRank(b) || compareResources(a, b);
}

function topologyPlacementRank(resource) {
  const type = resource.type || '';
  if (type.includes('nat_gateway')) return 10;
  if (type.includes('internet_gateway')) return 20;
  if (type.includes('eip')) return 30;
  return 100;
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
window.addEventListener('resize', drawTopologyConnections);
loadResources();
