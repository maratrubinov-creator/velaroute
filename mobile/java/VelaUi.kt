@file:OptIn(androidx.compose.material3.ExperimentalMaterial3Api::class, androidx.compose.ui.ExperimentalComposeUiApi::class)
package app.velaroute.mobile

import android.os.Build
import androidx.activity.compose.BackHandler
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.SystemBarStyle
import androidx.compose.animation.*
import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.*
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.automirrored.rounded.List
import androidx.compose.ui.platform.testTag
import androidx.compose.material.icons.rounded.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.*
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.vectorResource
import androidx.compose.ui.semantics.*
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.*
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.*
import app.velaroute.android.R

private data class Profile(val id:Int,val label:String,val protocol:String)
private data class Prompt(val title:String,val body:String,val action:String,val run:Runnable)
private val themes=listOf("Системная","Тёмная","Светлая")
private val providers=listOf("Авто","Cloudflare","Quad9","Google Public DNS")
private val editorPolicy=DialogProperties(securePolicy=SecureFlagPolicy.SecureOn)

class VelaUi(private val a:Main) {
    private var profiles by mutableStateOf(emptyList<Profile>())
    private var selected by mutableIntStateOf(0)
    private var theme by mutableIntStateOf(0)
    private var dns by mutableIntStateOf(0)
    private var active by mutableStateOf(false)
    private val hosts=mutableStateMapOf<Int,String>()
    private val latency=mutableStateMapOf<Int,String>()
    private var rename by mutableStateOf<Profile?>(null)
    private var quality by mutableIntStateOf(0)
    private var testingDNS by mutableStateOf(false)
    private var reportDNS by mutableStateOf<String?>(null)
    private var hostRevision by mutableStateOf(0)
    fun dnsProgress(value:Boolean){testingDNS=value}
    fun dnsResult(value:String){reportDNS=value}
    fun refreshedProfiles(){hosts.clear();latency.clear();hostRevision++;reload()}
    private var log by mutableStateOf("")
    private var guard by mutableStateOf(false)
    private var routing by mutableStateOf(false)
    private var bootVpn by mutableStateOf(false)
    private var routeMode by mutableIntStateOf(0)
    private var routeApps by mutableStateOf(emptySet<String>())
    fun diagnostics(value:String){log=value}
    private var stats by mutableStateOf("")
    fun pingResult(id:Int,value:String){if(profiles.any{it.id==id})latency[id]=value else latency.remove(id)}
    private var detail by mutableStateOf("")
    private var locked by mutableStateOf(false)
    private var sheet by mutableStateOf(false)
    private var subscribed by mutableStateOf(false)
    private var subscription=false
    private var draft by mutableStateOf<String?>(null)
    private var prompt by mutableStateOf<Prompt?>(null)
    private var loading by mutableStateOf<String?>(null)
    private var choice by mutableStateOf("")
    private val colors:ColorScheme @Composable get()=MaterialTheme.colorScheme

    fun report(up:Boolean,text:String,busy:Boolean,health:Int,metrics:String){active=up;detail=text;locked=busy;quality=health;stats=metrics}
    private var minimized=false
    fun progress(value:String?){
        if(value==null)minimized=false
        if(!minimized)loading=value
    }
    private fun minimize(){minimized=true;loading=null}
    fun confirm(title:String,body:String,action:String,run:Runnable){prompt=Prompt(title,body,action,run)}
    fun add(){sheet=true}
    fun editor(value:String){
        val text=value.trim().removePrefix("\uFEFF").trim()
        subscription=text.startsWith("https://") && !text.contains('\n')
        if(subscription && subscribed){a.toast("Сначала отключите прежнюю подписку в настройках");return}
        draft=text
    }
    fun reload(){
        subscribed=a.prefs.contains("feedUrl")
        val p=a.prefs
        bootVpn=p.getBoolean("bootVpn",false)
        routeMode=p.getInt("routeMode",0)
        routeApps=p.getStringSet("routeApps",emptySet())?.toSet().orEmpty()
        log=a.timings();guard=p.getBoolean("guard",false)
        theme=p.getInt("theme",0).coerceIn(themes.indices)
        dns=p.getInt("dns",0).coerceIn(providers.indices)
        selected=a.selected()
        profiles=(1..p.getInt("count",0)).filter{p.contains("data"+it)}
            .map{Profile(it,p.getString("name"+it,null)?:"Профиль №"+it,a.protocol(it))}
        val ids=profiles.map{it.id}.toSet()
        latency.keys.retainAll(ids)
        hosts.keys.retainAll(ids)
    }
    private fun store(key:String,value:Int){a.prefs.edit().putInt(key,value).apply();reload()}

    fun mount(){
        reload()
        a.setContent {
            val dark=theme==1 || (theme==0 && isSystemInDarkTheme())
            val scheme=if(Build.VERSION.SDK_INT>=31){
                if(dark) dynamicDarkColorScheme(a) else dynamicLightColorScheme(a)
            }else if(dark) darkColorScheme(primary=Color(0xFFA9C7FF),onPrimary=Color(0xFF003063),
                primaryContainer=Color(0xFF184779),onPrimaryContainer=Color(0xFFD6E4FF))
            else lightColorScheme(primary=Color(0xFF155CA5),onPrimary=Color.White,
                primaryContainer=Color(0xFFD6E4FF),onPrimaryContainer=Color(0xFF002F62))
            LaunchedEffect(dark){
                val style=if(dark) SystemBarStyle.dark(0) else SystemBarStyle.light(0,0x66000000)
                a.enableEdgeToEdge(style,style)
            }
            MaterialTheme(colorScheme=scheme){
                var settings by rememberSaveable{mutableStateOf(false)}
                val goBack:()->Unit={if(routing)routing=false else settings=false}
                BackHandler(settings,goBack)
                Scaffold(modifier=Modifier.semantics { testTagsAsResourceId=true },
                    topBar={TopAppBar(
                        title={Text(if(routing)"Приложения" else if(settings)"Настройки" else "VelaRoute",fontWeight=FontWeight.SemiBold)},
                        navigationIcon={
                            if(settings) IconButton(onClick=goBack){
                                Icon(Icons.AutoMirrored.Rounded.ArrowBack,"Назад")
                            } else Image(painterResource(R.drawable.vela),null,Modifier.padding(start=16.dp,end=10.dp).size(32.dp))
                        },
                        actions={if(!settings) IconButton(onClick={settings=true}){
                            Icon(Icons.Rounded.Settings,"Настройки")
                        }}
                    )},
                    floatingActionButton={if(!settings) ExtendedFloatingActionButton(
                        modifier=Modifier.testTag("add_profile").semantics{contentDescription="Добавить профиль"},
                        text={Text("Добавить профиль")},icon={Icon(Icons.Rounded.Add,null)},onClick={add()})}
                ){pad->
                    AnimatedContent(settings,Modifier.padding(pad).fillMaxSize(),label="screen"){show->
                        if(!show) Home() else if(!routing) Settings() else AppPicker(a,routeMode,routeApps){mode,names->
                            if(active||locked)a.toast("Сначала отключите VPN") else {
                                a.prefs.edit().putInt("routeMode",mode).putStringSet("routeApps",names).apply()
                                routing=false
                                reload()
                            }
                        }
                    }
                }
                Modals()
            }
        }
    }

    @Composable private fun Home(){
        LaunchedEffect(profiles,hostRevision){
            for(p in profiles){
                if(p.id !in hosts){
                    val host=kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO){a.profileHost(p.id)}
                    if(profiles.any{it.id==p.id})hosts[p.id]=host
                }
            }
        }
        BoxWithConstraints(Modifier.fillMaxSize()){
            if(maxWidth>=720.dp){
                Row(Modifier.fillMaxSize().padding(horizontal=24.dp),horizontalArrangement=Arrangement.spacedBy(24.dp)){
                    Column(Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(vertical=16.dp)){Connection()}
                    Profiles(Modifier.weight(1f),false)
                }
            }else Profiles(Modifier.fillMaxSize().padding(horizontal=16.dp),true)
        }
    }

    @Composable private fun Connection(){
        val chosen=profiles.find{it.id==selected}
        val failed=detail.startsWith("Нет сети")||detail.startsWith("Не удалось")||detail.startsWith("Движок")
        val starting=detail.startsWith("Смена сети")||detail.startsWith("Переподключение")||detail=="Подключение…"||detail=="Отключение…"
        val tunnel=active&&detail.contains("VPN активен")
        val ready=tunnel&&quality==1
        val unconfirmed=tunnel&&quality==2
        val title=when{
            detail.startsWith("Нет сети")->"Ожидание сети"
            failed->"Ошибка подключения"
            starting->detail
            ready->"Связь подтверждена"
            unconfirmed->"Связь не подтверждена"
            tunnel->"Проверка связи…"
            active->"Служба запущена"
            else->"VPN отключён"
        }
        val fill by animateColorAsState(when{
            failed||unconfirmed->colors.errorContainer
            ready->colors.primaryContainer
            else->colors.surfaceContainerHigh
        },label="status")
        val ink=when{failed||unconfirmed->colors.onErrorContainer;ready->colors.onPrimaryContainer;else->colors.onSurface}
        Surface(color=fill,contentColor=ink,shape=MaterialTheme.shapes.extraLarge){
            Column(Modifier.fillMaxWidth().padding(24.dp),verticalArrangement=Arrangement.spacedBy(12.dp)){
                Row(verticalAlignment=Alignment.CenterVertically,horizontalArrangement=Arrangement.spacedBy(12.dp)){
                    Surface(shape=CircleShape,color=ink.copy(alpha=.09f),contentColor=ink){
                        Box(Modifier.size(48.dp),contentAlignment=Alignment.Center){
                            if(starting) CircularProgressIndicator(Modifier.size(24.dp),color=ink,strokeWidth=3.dp)
                            else Icon(if(ready)Icons.Rounded.CheckCircle else if(failed||unconfirmed)Icons.Rounded.Warning else Icons.Rounded.Lock,null)
                        }
                    }
                    Text(title,Modifier.semantics{liveRegion=LiveRegionMode.Polite},style=MaterialTheme.typography.headlineSmall)
                }
                Text(chosen?.label?:"Добавьте профиль для подключения",style=MaterialTheme.typography.titleMedium,
                    maxLines=2,overflow=TextOverflow.Ellipsis)
                if(tunnel) Text(if(ready)detail.substringAfterLast(" · ") else "VPN активен · "+detail.substringBefore(" · "),style=MaterialTheme.typography.bodyMedium)
                if(unconfirmed)Text(if(detail.startsWith("Hysteria")||detail.startsWith("VLESS"))"Нет ответа DNS через туннель. Проверьте DNS и доступность сервера." else "Нет свежего обмена ключами. Проверьте сервер и доступ к UDP.",style=MaterialTheme.typography.bodyMedium)
                if(failed)Text(detail,style=MaterialTheme.typography.bodyMedium)
                if(active&&stats.isNotEmpty())Text(stats,style=MaterialTheme.typography.bodySmall)
                if(ready) TextButton(enabled=!locked&&!stats.contains("Проверка IP…"),onClick={
                    confirm("Внешний IP","Сервис ipwho.is увидит адрес выхода VPN. Проверить страну и провайдера?","Проверить"){
                        try{a.startService(android.content.Intent(a,Tunnel::class.java).setAction("exit-info"))}
                        catch(_:IllegalStateException){stats+="\nСлужба недоступна"}
                    }
                }){Text("Внешний IP и провайдер")}
                if(chosen!=null||active) Button(onClick={a.toggle()},enabled=!locked,
                    modifier=Modifier.fillMaxWidth().heightIn(min=56.dp)){
                    Icon(if(active)Icons.Rounded.Close else Icons.Rounded.PlayArrow,null)
                    Spacer(Modifier.width(8.dp))
                    Text(if(active)"Отключить" else "Подключить",style=MaterialTheme.typography.titleMedium)
                }
            }
        }
    }

    @Composable private fun Profiles(mod:Modifier,showStatus:Boolean){
        LazyColumn(mod.selectableGroup(),contentPadding=PaddingValues(top=12.dp,bottom=112.dp),
            verticalArrangement=Arrangement.spacedBy(6.dp)){
            if(showStatus)item{Connection()}
            item{
                Row(Modifier.fillMaxWidth().padding(start=8.dp,top=8.dp),verticalAlignment=Alignment.CenterVertically){
                    Text("Профили",Modifier.weight(1f),style=MaterialTheme.typography.titleLarge)
                    val running=latency.values.any{it=="…"}
                    if(profiles.isNotEmpty())TextButton(enabled=!running&&!locked&&!active,onClick={
                        profiles.forEach{latency[it.id]="…";a.ping(it.id)}
                    }){Text(if(running)"Проверка…" else "Пинг всех")}
                }
            }
            if(profiles.isEmpty())item{
                Text("Импортируйте ссылку VLESS REALITY, AmneziaWG, Hysteria 2 или файл конфигурации.",
                    Modifier.padding(horizontal=8.dp),color=colors.onSurfaceVariant)
            }
            items(profiles,key={it.id}){p->
                var menu by remember{mutableStateOf(false)}
                val checked=p.id==selected
                val fill by animateColorAsState(if(checked)colors.secondaryContainer else colors.surfaceContainer,label="row")
                Surface(shape=MaterialTheme.shapes.large,color=fill,
                    contentColor=if(checked)colors.onSecondaryContainer else colors.onSurface){
                    Row(Modifier.fillMaxWidth().padding(end=4.dp),verticalAlignment=Alignment.CenterVertically){
                        Row(Modifier.weight(1f).selectable(checked,enabled=!active&&!locked,role=Role.RadioButton){
                            store("selected",p.id)
                        }.heightIn(min=68.dp).padding(horizontal=16.dp,vertical=10.dp),
                            verticalAlignment=Alignment.CenterVertically,horizontalArrangement=Arrangement.spacedBy(14.dp)){
                            RadioButton(checked,onClick=null)
                            Column{
                                Text(p.label,style=MaterialTheme.typography.titleMedium,maxLines=3,overflow=TextOverflow.Ellipsis)
                                val host=hosts[p.id].orEmpty()
                                if(host.isNotEmpty())Text(host,style=MaterialTheme.typography.bodyMedium,color=colors.onSurfaceVariant,maxLines=2,overflow=TextOverflow.Ellipsis)
                                val info=listOfNotNull(p.protocol.takeIf{it!=p.label},latency[p.id]).joinToString("  ·  ")
                                if(info.isNotBlank())Text(info,style=MaterialTheme.typography.bodySmall)
                            }
                        }
                        Box{
                            IconButton(enabled=!active&&!locked,onClick={menu=true}){Icon(Icons.Rounded.MoreVert,"Действия профиля "+p.label)}
                            DropdownMenu(expanded=menu,onDismissRequest={menu=false}){
                                DropdownMenuItem(text={Text("Переименовать")},leadingIcon={Icon(Icons.Rounded.Edit,null)},
                                    onClick={menu=false;rename=p})
                                DropdownMenuItem(text={Text("Удалить",color=colors.error)},leadingIcon={Icon(Icons.Rounded.Delete,null,tint=colors.error)},
                                    onClick={menu=false;confirm("Удалить профиль?","«"+p.label+"» будет удалён с этого устройства.","Удалить"){a.remove(p.id)}})
                            }
                        }
                    }
                }
            }
        }
    }

    @Composable private fun Settings(){
        Column(Modifier.fillMaxHeight().verticalScroll(rememberScrollState()).padding(16.dp),
            horizontalAlignment=Alignment.CenterHorizontally){
            Column(Modifier.widthIn(max=640.dp).fillMaxWidth(),verticalArrangement=Arrangement.spacedBy(6.dp)){
                Text("Подключение",Modifier.padding(8.dp),color=colors.primary,style=MaterialTheme.typography.titleSmall)
                Setting(Icons.Rounded.PlayArrow,"Подключаться после перезагрузки",if(bootVpn)"Выбранный профиль · после разблокировки" else "Выключено"){
                    if(!bootVpn&&!QuickVpn.ready(a,a.prefs))a.toast("Сначала подключитесь вручную и разрешите VPN")
                    else {
                        bootVpn=!bootVpn
                        a.prefs.edit().putBoolean("bootVpn",bootVpn).apply()
                    }
                }
                Setting(Icons.AutoMirrored.Rounded.List,"DNS",providers[dns]){choice="dns"}
                Setting(Icons.AutoMirrored.Rounded.List,"Раздельное туннелирование",when(routeMode){
                    AppRouting.EXCLUDE->"Напрямую · ${routeApps.size}"
                    AppRouting.INCLUDE->"Только через VPN · ${routeApps.size}"
                    else->"Все приложения через VPN"
                },"app_routing"){
                    if(active||locked)a.toast("Сначала отключите VPN") else routing=true
                }
                Setting(Icons.Rounded.Lock,"Kill Switch",if(guard)"Включён для полного туннеля" else "Выключен"){
                    if(active||locked)a.toast("Сначала отключите VPN") else {
                        guard=!guard
                        a.prefs.edit().putBoolean("guard",guard).apply()
                    }
                }
                Text(if(guard)"При сбое блокируются только приложения в VPN. Исключения сохраняют прямой доступ. Прямой доступ к IP сервера отключён. При остановке службы защита снимается." else "Выбор DNS применяется при следующем подключении. Трафик к IP сервера идёт напрямую.",
                    Modifier.padding(8.dp),style=MaterialTheme.typography.bodyMedium,color=colors.onSurfaceVariant)
                Text("Приложение",Modifier.padding(start=8.dp,top=20.dp,bottom=8.dp),color=colors.primary,style=MaterialTheme.typography.titleSmall)
                Setting(Icons.Rounded.Settings,"Тема",themes[theme]){choice="theme"}
                Setting(Icons.Rounded.Refresh,"Проверить обновления","VelaRoute 0.19.4 (24)"){a.updates.check()}
                Setting(Icons.Rounded.Refresh,"Проверить DNS",if(testingDNS)"Проверка…" else if(active)"Сначала отключите VPN" else "Cloudflare, Quad9 и Google · HTTPS"){
                    if(active||locked)a.toast("Сначала отключите VPN")
                    else if(!testingDNS)confirm("Проверить DNS?","Запрос example.com без VPN. Три DNS-сервиса увидят ваш IP.","Проверить"){a.testDNS()}
                }
                Setting(Icons.Rounded.Refresh,"Диагностика подключения",log){
                    a.prefs.edit().remove("timings").apply()
                    log=a.timings()
                    a.toast("Журнал очищен")
                }
                Text("Последние 8 событий при открытом приложении. Время от нажатия кнопки. Нажмите на журнал для очистки.",Modifier.padding(horizontal=8.dp),style=MaterialTheme.typography.bodySmall)
                if(!subscribed)Setting(Icons.Rounded.Refresh,"Добавить подписку","HTTPS · до 64 профилей"){subscription=true;draft=""}
                if(subscribed){
                    Setting(Icons.Rounded.Refresh,"Обновить подписку","Автоматически раз в сутки при отключённом VPN"){a.feeds.update(null,false)}
                    Setting(Icons.Rounded.Edit,"Отключить подписку","Сохранить профили на устройстве"){
                        confirm("Отключить подписку?","Ссылка будет удалена, профили останутся.","Отключить"){a.feeds.detach()}
                    }
                }
                Text("AmneziaWG 3.1  ·  Hysteria 2.14.1  ·  Xray 26.11.9",Modifier.padding(8.dp),style=MaterialTheme.typography.bodySmall,color=colors.onSurfaceVariant)
            }
        }
    }

    @Composable private fun Setting(icon:ImageVector,title:String,sub:String,tag:String?=null,action:()->Unit){
        ListItem(headlineContent={Text(title)},supportingContent={Text(sub)},leadingContent={Icon(icon,null)},
            colors=ListItemDefaults.colors(containerColor=colors.surfaceContainer),
            modifier=Modifier.then(if(tag==null)Modifier else Modifier.testTag(tag).semantics{contentDescription=title}).clip(MaterialTheme.shapes.large).clickable(onClick=action))
    }

    @Composable private fun Modals(){
        reportDNS?.let{result->
            AlertDialog(onDismissRequest={reportDNS=null},title={Text("Проверка DNS · HTTPS")},
                text={Text(result+"\n\nМеньшее время означает более быстрый ответ DNS. Настройки не изменены.")},
                confirmButton={TextButton(onClick={reportDNS=null}){Text("Закрыть")}})
        }
        if(sheet) ModalBottomSheet(sheetState=rememberModalBottomSheetState(skipPartiallyExpanded=true),onDismissRequest={sheet=false}){
            Column(Modifier.semantics{testTagsAsResourceId=true}.verticalScroll(rememberScrollState()).navigationBarsPadding().padding(start=16.dp,end=16.dp,bottom=24.dp),verticalArrangement=Arrangement.spacedBy(8.dp)){
                Text("Добавить профиль",Modifier.padding(8.dp),style=MaterialTheme.typography.headlineSmall)
                Setting(ImageVector.vectorResource(R.drawable.scan_qr),"Сканировать QR","Камерой устройства","scan_profile"){sheet=false;a.scan()}
                Setting(ImageVector.vectorResource(R.drawable.clipboard),"Вставить из буфера обмена","Ссылка или конфигурация","paste_profile"){val text=a.clipboard();sheet=false;editor(text)}
                Setting(ImageVector.vectorResource(R.drawable.open_file),"Добавить из файла","Конфигурация до 256 КиБ","file_profile"){sheet=false;a.file()}
            }
        }
        rename?.let{p->
            var value by remember(p.id){mutableStateOf(p.label)}
            val ok=value.isNotBlank()&&Main.validTitle(value)
            AlertDialog(onDismissRequest={rename=null},title={Text("Название профиля")},
                text={OutlinedTextField(value,{value=it},label={Text("Название")},singleLine=true,isError=!ok)},
                confirmButton={TextButton(enabled=ok&&!active,onClick={
                    if(a.prefs.contains("data"+p.id))a.prefs.edit().putString("name"+p.id,value.trim()).apply()
                    rename=null;reload()
                }){Text("Сохранить")}},
                dismissButton={TextButton(onClick={rename=null}){Text("Отмена")}})
        }
        draft?.let{Editor(it)}
        if(choice.isNotEmpty()){
            val isDns=choice=="dns"
            AlertDialog(onDismissRequest={choice=""},title={Text(if(isDns)"DNS" else "Тема")},
                text={Column(Modifier.selectableGroup().verticalScroll(rememberScrollState())){
                    (if(isDns)providers else themes).forEachIndexed{i,name->
                        val checked=i==(if(isDns)dns else theme)
                        Row(Modifier.fillMaxWidth().selectable(checked,role=Role.RadioButton){
                            store(choice,i);choice=""
                        }.heightIn(min=52.dp),verticalAlignment=Alignment.CenterVertically){
                            RadioButton(checked,null);Spacer(Modifier.width(16.dp));Text(name)
                        }
                    }
                }},confirmButton={TextButton(onClick={choice=""}){Text("Отмена")}})
        }
        prompt?.let{p->
            AlertDialog(onDismissRequest={prompt=null},title={Text(p.title)},text={Text(p.body)},
                dismissButton={TextButton(onClick={prompt=null}){Text("Отмена")}},
                confirmButton={TextButton(onClick={prompt=null;p.run.run()}){
                    Text(p.action,color=if(p.action=="Удалить")colors.error else colors.primary)
                }})
        }
        loading?.let{title->
            AlertDialog(onDismissRequest={minimize()},text={Column{
                Text(title);Spacer(Modifier.height(16.dp));LinearProgressIndicator(Modifier.fillMaxWidth())
            }},confirmButton={TextButton(onClick={minimize()}){Text("Свернуть")}})
        }
    }

    @Composable private fun Editor(initial:String){
        var name by remember{mutableStateOf("")}
        var raw by remember{mutableStateOf(initial)}
        var error by remember{mutableStateOf<String?>(null)}
        AlertDialog(properties=editorPolicy,onDismissRequest={draft=null},title={Text(if(subscription)"Подписка" else "Новый профиль")},
            text={Column(Modifier.verticalScroll(rememberScrollState()),verticalArrangement=Arrangement.spacedBy(12.dp)){
                if(subscription) Text("Обновление раз в сутки при открытом приложении и отключённом VPN. Провайдер увидит ваш IP.") else OutlinedTextField(name,{name=it;error=null},Modifier.fillMaxWidth(),label={Text("Название (необязательно)")},singleLine=true)
                OutlinedTextField(raw,{raw=it;error=null},Modifier.fillMaxWidth(),label={Text(if(subscription)"HTTPS-ссылка" else "Ключ или конфигурация")},
                    keyboardOptions=KeyboardOptions(keyboardType=KeyboardType.Password),
                    visualTransformation=PasswordVisualTransformation(),minLines=2,maxLines=5,isError=error!=null)
                error?.let{Text(it,color=colors.error)}
            }},
            dismissButton={TextButton(onClick={draft=null}){Text("Отмена")}},
            confirmButton={TextButton(enabled=raw.isNotBlank(),onClick={
                error=if(subscription){if(!raw.trim().startsWith("https://"))"Нужна HTTPS-ссылка" else {a.feeds.update(raw.trim(),false);null}}else a.save(name,raw)
                if(error==null)draft=null
            }){Text("Сохранить")}})
    }
}
