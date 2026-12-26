import { ref } from 'vue'
import { guidance, helpText, type Topic } from '@/locales/panelHelp'

export const inspecting = ref(false)
export const controls = [
  'button','a[href]','.v-card--link','.v-list-item--clickable','.v-btn-toggle button','.v-pagination button','.v-slide-group__next','.v-slide-group__prev','[tabindex="0"][aria-label]','summary','input','textarea','select','label[for]','[data-help]',
  '.v-field','.v-selection-control','.v-chip--link','.v-list-item--link','.v-icon--clickable',
  '.v-data-table__th--sortable','.v-expansion-panel-title','.v-slider','.v-btn',
  '[role="button"]','[role="tab"]','[role="switch"]','[role="option"]','[role="menuitem"]',
  '[role="checkbox"]','[role="link"]','[role="slider"]','[contenteditable="true"]','[draggable="true"]',
].join(',')

export function controlAt(target: EventTarget | null) {
  if (!(target instanceof Element) || target.closest('[data-guide-ui],.v-tooltip')) return
  const el = target.closest<HTMLElement>(controls)
  if (!el || el.closest('.navigation-edge')) return
  if (el.matches('input,textarea,label,.v-field,.v-selection-control')) {
    return el.closest<HTMLElement>('.v-input') || el
  }
  return el
}

// Only compare translated UI labels with known keys. Never echo values, URLs,
// client names, clipboard contents or form state into the help overlay.
const keys: Partial<Record<Topic,string>> = {
  strict:'ops.strict ops.strictDevice', start:'client.delayStart ops.firstUse',
  auto:'client.autoReset client.resetDays client.resetCycle client.billingDay ops.ResetDays',
  encode:'setting.subEncode', info:'setting.subInfo', prefix:'setting.subRemarkPrefix',
  interval:'setting.update', history:'setting.trafficAge', session:'setting.sessionAge',
  exclude:'main.backup.exclChanges main.backup.exclStats',
  factor:'ops.enroll ops.factor ops.enable ops.disable ops.authStep ops.code',
  acme:'tls.acme.caProvider tls.acme.httpChallenge tls.acme.tlsChallenge tls.acme.dns01 tls.acme.defaultDomain tls.acme.altPorts tls.acme.dataDir tls.acme.disableChallenges tls.acme.extAcc',
  mtls:'tls.mutual tls.clientAuth tls.clientCa tls.clientCaPath tls.clientCert tls.clientCertPath tls.clientKey tls.clientKeyPath',
  bind:'basic.routing.defaultIf basic.routing.autoBind dial.bindIf dial.bindIp4 dial.bindIp6',
  keep:'listen.tcpKeepAlive listen.tcpKeepAliveInterval dial.tcpKeepAlive dial.tcpKeepAliveInterval ops.keepAlive quic.keepAlive',
  tun:'setting.tun setting.excludePkg ops.autoRoute ops.autoRedirect ops.strictRoute ops.stackNet',
  refund:'ops.refund ops.resolve ops.refunds ops.reason', retry:'ops.retry',
  save:'actions.save actions.apply actions.set', add:'actions.add actions.new dns.add dns.rule.add ruleset.add rule.add',
  edit:'actions.edit', delete:'actions.del admin.delChanges', clone:'actions.clone',
  bulk:'actions.editbulk actions.addbulk actions.delbulk', test:'actions.test actions.testAll urlTest.url urlTest.custom',
  close:'actions.close no', order:'actions.moveDown actions.moveUp actions.sort', generate:'actions.generate',
  copy:'copyToClipboard client.copyPage', import:'actions.import actions.replace endpoint.import.title',
  export:'a11y.download main.backup.sbConfig', backup:'main.backup.title main.backup.backup',
  restore:'main.backup.restore', stats:'main.stats.title stats.graphTitle stats.liveSpeed stats.trafficUsage stats.autoRefresh',
  reset:'actions.resetTraffic', disconnect:'actions.closeSessions sessions.closeAll', filter:'a11y.filter',
  core:'actions.restartSb', restart:'actions.restartApp', navigation:'a11y.menu',
  theme:'a11y.theme theme.appearance theme.classic theme.dark theme.light theme.system', language:'a11y.language',
  logout:'menu.logout', login:'login.title', menu:'a11y.tools', qr:'a11y.qrCode',
  settings:'pages.settings setting.interface', tiles:'main.tiles pages.home', pulse:'pages.pulse',
  basics:'pages.basics', inbound:'pages.inbounds objects.inbound in.sSide listen.options',
  outbound:'pages.outbounds objects.outbound dial.options', endpoint:'pages.endpoints objects.endpoint',
  service:'pages.services objects.service', admin:'pages.admins admin.changeCred',
  client:'pages.clients client.inboundTags', ip:'client.ipLimit ops.IPLimit', devices:'client.deviceLimit ops.DeviceLimit',
  connections:'client.connectionLimit ops.ConnectionLimit', rate:'client.uploadMbps client.downloadMbps', calendar:'date.expiry',
  quota:'stats.volume', time:'setting.timeLoc', tag:'objects.tag', listen:'setting.addr objects.listen',
  port:'setting.port in.port out.port setting.mixedPort', path:'setting.path setting.webPath',
  tls:'pages.tls objects.tls tls.enable tls.cert tls.key tls.keyPath tls.certPath setting.sslKey setting.sslCert',
  verify:'tls.insecure', secret:'types.pw tls.privKey basic.exp.secret ops.clientPass ops.userKey ops.macKey', mux:'mux.enable objects.multiplex',
  timeout:'dial.connTimeout transport.idleTimeout transport.pingTimeout tls.handshakeTimeout quic.idleTimeout',
  protocol:'protocol objects.transport transport.enable transport.path transport.host transport.grpcServiceName tls.minVer tls.maxVer',
  dns:'basic.routing.defaultDns pages.dns dns.title dns.server dns.firstServer dial.domainResolver setting.globalDns setting.directDns',
  cache:'dns.disableCache', route:'pages.rules objects.rule rule.conditions rule.options rule.mode rule.process',
  direct:'setting.routeFinal basic.routing.defaultOut rule.import.finalOutbound', invert:'rule.invert', ruleset:'objects.ruleset rule.ruleset',
  domain:'rule.domain rule.domainSufix', cidr:'rule.srcCidr rule.ip', app:'release.appCenter',
  sub:'setting.sub setting.jsonSub setting.clashSub setting.subUri', pay:'ops.store ops.plan ops.applyPlan ops.apply', bot:'telegram.title telegram.admin telegram.token telegram.enable',
  logs:'basic.log.title basic.log.level admin.changes',
}
const hintKeys: Record<string,string> = {
  'ops.forget':'ops.forgetHint','ops.all':'ops.forgetHint','ops.link':'ops.match',
  'ops.schedule':'ops.local','ops.interval':'ops.local','ops.keep':'ops.local',
  'tls.echPublicName':'tls.echPublicNameAbout','endpoint.import.title':'endpoint.import.hint',
  'actions.stopCore':'setting.maintenanceOnHint', 'actions.startCore':'setting.maintenanceOnHint',
  'actions.migrateLink':'linkEffect.migrateLink', 'actions.rotateLink':'linkEffect.rotateLink',
  'actions.disableLegacy':'linkEffect.disableLegacy','client.clearStrikes':'client.confirmRestoreIP',
  'setting.domain':'setting.domainHint','setting.subPulseOrder':'setting.subPulseHelp',
  'setting.nodeNames':'setting.nodeHelp','setting.defaultName':'setting.nodeHelp','setting.overrideName':'setting.nodeHelp',
  'admin.api.title':'admin.api.msg', 'bulk.changeLimits':'bulk.limitHint',
  'setting.keepAddress':'setting.listenerBeforeRestart', 'update.now':'update.confirm',
}
const icons: Partial<Record<Topic,string>> = {
  add:'plus plus-circle plus-box', delete:'delete delete-outline file-remove delete-sweep trash-can-outline',
  edit:'pencil file-edit account-edit', refresh:'refresh reload', close:'close close-box close-circle',
  filter:'magnify filter filter-menu filter-menu-outline', clone:'content-duplicate',
  copy:'content-copy clipboard-outline', qr:'qrcode qrcode-scan', generate:'key-star',
  stats:'chart-line chart-box-outline', core:'restart', menu:'tools dots-vertical dots-horizontal',
  logs:'list-box-outline', order:'arrow-down arrow-up drag-vertical', test:'speedometer',
  export:'download download-multiple', import:'upload', save:'content-save', navigation:'menu',
  theme:'palette-outline', language:'translate',
}
const byIcon = new Map<string,Topic>()
for (const [topic,names] of Object.entries(icons)) {
  for (const icon of names.split(' ')) byIcon.set('mdi-'+icon, topic as Topic)
}
const normalize = (s?:string|null) => s?.trim().toLowerCase().replace(/\s+/g,' ') || ''

// The original protocol forms share namespaces, even when their controls
// are rendered by different dialogs. More specific descriptions win below.
const families:Record<string,Topic> = {
  'tls.acme':'acme', tls:'tls', mux:'mux', quic:'protocol', transport:'protocol',
  'dns.rule':'dns', dns:'dns', rule:'route', ruleset:'ruleset', 'basic.routing':'route',
  'rule.import':'import','endpoint.import':'import','basic.log':'logs',
  'types.wg':'endpoint','types.tun':'tun','types.lb':'test','types.ts':'endpoint',
  'types.openconnect':'protocol','types.openvpn':'protocol','types.hy':'protocol',
  'types.naive':'protocol','types.vmess':'protocol','types.vless':'protocol',
  'types.tuic':'protocol','types.ssh':'protocol','types.anytls':'protocol',
}
export function createGuide(locale:string, lookup:(key:string)=>string, section:(key:string)=>object=()=>({})) {
  const text = (id:Topic) => helpText(locale,id)
  const labels = new Map<string,string>()
  function map(key:string,value:string) {
    const name=normalize(lookup(key))
    if (name && value) labels.set(name,value)
  }
  for(const [prefix,id] of Object.entries(families)) {
    for(const [key,value] of Object.entries(section(prefix))) {
      if(typeof value==='string' && !value.includes('{') && value.length<80) {
        const name = normalize(value)
        if(name && !labels.has(name)) labels.set(name,text(id))
      }
      if(key.endsWith('Hint') && typeof value==='string' && !value.includes('{')) {
        map(prefix+'.'+key.slice(0,-4),value)
      }
    }
  }
  for(const [id,names] of Object.entries(keys)) {
    for(const key of names.split(' ')) map(key,text(id as Topic))
  }
  for(const [key,hint] of Object.entries(hintKeys)) map(key,lookup(hint))
  for(const name of ['trustedProxies','changesLog','changesAge','statsBucketSeconds','globalReset','subCustomHeaders']){
    map('setting.'+name,lookup('setting.'+name+'Hint'))
  }
  for(const [name,id] of Object.entries({sni:'sni',uuid:'secret',alpn:'protocol','xs-pay':'pay','liquid glass':'theme'})){
    labels.set(name,text(id as Topic))
  }

  return (el:HTMLElement, page:string) => {
    const own=el.dataset.helpText || el.querySelector<HTMLElement>('[data-help-text]')?.dataset.helpText ||
      (el.matches('.v-input') ? (el.nextElementSibling as HTMLElement|null)?.dataset?.helpText : '')
    if (own) return own
    if(el.dataset.help && Object.hasOwn(guidance,el.dataset.help)) return text(el.dataset.help as Topic)
    if(page==='pages.login' && el.matches('.v-text-field:not(.v-select), input, button[type="submit"]')) return text('login')
    if(el.matches('.v-data-table__th--sortable')) return text('sort')
    if(el.closest('.node-names') && !el.querySelector('.mdi-delete-outline')) return lookup('setting.nodeHelp')
    if(el.matches('summary,.v-expansion-panel-title')) return text('expand')
    const label=el.querySelector('label,.v-label,.v-list-item-title,.v-btn__content')?.textContent
    const name=el.getAttribute('aria-label') || label || (el.matches('button')?el.textContent:'')
    if (el.matches('.v-switch,.v-checkbox') && normalize(name)===normalize(lookup('enable'))) return text('switch')
    const specific=labels.get(normalize(name))
    if(specific) return specific
    const icon=el.matches('.mdi')?el:el.querySelector('.mdi')
    if(icon && !el.matches('.v-input')){
      for(const cls of Array.from(icon.classList)) {
        const id=byIcon.get(cls)
        if(id) return text(id)
      }
    }
    const group=el.closest('details')?.querySelector<HTMLElement>(':scope > summary [data-help-text]')?.dataset.helpText
    if(group) return group
    if(el.closest('.v-pagination')) return text('tab')
    if(el.closest('.pulse')) return text('pulse')
    if(el.matches('.v-tab,[role=tab],.v-list-item--link')) return text('tab')
    if(el.closest('.dashboard-tools')) return text('tiles')
    if(el.matches('.v-select--multiple,.v-combobox--multiple,select[multiple]')) return text('multi')
    if(el.matches('.v-select,.v-combobox,.v-autocomplete,select,[role=option]')) return text('select')
    if(el.matches('.v-switch,.v-checkbox,.v-selection-control,[role=switch],[role=checkbox],input[type=checkbox],.v-radio-group')) return text('switch')
    if(el.matches('.v-input,.v-field,input,textarea,select')) return text('field')
    if(el.matches('[aria-haspopup]')) return text('menu')
    if(el.matches('a[href]')) return text('navigation')
    const pageHint=labels.get(normalize(lookup(page)))
    if(pageHint) return pageHint
    return text('action')
  }
}
