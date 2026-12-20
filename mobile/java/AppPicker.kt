package app.velaroute.mobile

import android.content.Intent
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.toggleable
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

private data class Entry(val id:String,val title:String)

@Suppress("DEPRECATION")
private fun loadApps(a:Main):List<Entry>{
    val pm=a.packageManager
    return pm.queryIntentActivities(Intent(Intent.ACTION_MAIN).addCategory(Intent.CATEGORY_LAUNCHER),0)
        .mapNotNull{it.activityInfo?.applicationInfo}
        .filter{it.enabled && it.uid!=a.applicationInfo.uid}
        .distinctBy{it.packageName}
        .map{Entry(it.packageName,it.loadLabel(pm).toString().take(80))}
        .sortedBy{it.title.lowercase()}
}

@Composable
internal fun AppPicker(a:Main,initial:Int,saved:Set<String>,save:(Int,Set<String>)->Unit){
    var mode by remember{mutableIntStateOf(initial)}
    var selected by remember{mutableStateOf(saved)}
    var query by remember{mutableStateOf("")}
    var failed by remember{mutableStateOf(false)}
    var apps by remember{mutableStateOf<List<Entry>?>(null)}
    LaunchedEffect(a){
        try{apps=withContext(Dispatchers.IO){loadApps(a)}}
        catch(e:SecurityException){failed=true}
    }
    val missing=remember(apps,selected){if(apps==null)emptySet() else selected-apps.orEmpty().map{it.id}.toSet()}
    val rows=remember(apps,query,missing){
        (missing.map{Entry(it,"Недоступно · снимите отметку")}+apps.orEmpty())
            .filter{it.title.contains(query,true)||it.id.contains(query,true)}
    }
    Column(Modifier.fillMaxSize().padding(horizontal=16.dp)){
        LazyColumn(Modifier.weight(1f)){
            item{
                Text("Для всех профилей · применяется при подключении",style=MaterialTheme.typography.bodyMedium)
                listOf("Все через VPN","Кроме выбранных","Только выбранные").forEachIndexed{i,title->
                    ListItem(headlineContent={Text(title)},leadingContent={RadioButton(selected=mode==i,onClick=null)},
                        modifier=Modifier.selectable(selected=mode==i,role=Role.RadioButton,onClick={mode=i}))
                }
                Text(when(mode){
                    AppRouting.INCLUDE->"Только отмеченные приложения используют VPN. Остальные выходят напрямую."
                    AppRouting.EXCLUDE->"Отмеченные приложения выходят напрямую, остальные используют VPN."
                    else->"Трафик приложений следует маршрутам профиля."
                },style=MaterialTheme.typography.bodyMedium)
                if(mode!=AppRouting.ALL){
                    Text("Kill Switch не блокирует прямой доступ исключений. Системная блокировка Android может ограничить его.",
                        color=MaterialTheme.colorScheme.primary,style=MaterialTheme.typography.bodySmall,modifier=Modifier.padding(vertical=8.dp))
                    OutlinedTextField(query,{query=it},label={Text("Поиск по названию или пакету")},singleLine=true,modifier=Modifier.fillMaxWidth())
                    Row(Modifier.fillMaxWidth(),horizontalArrangement=Arrangement.SpaceBetween){
                        Text("Выбрано · ${selected.size} / ${AppRouting.MAX}",Modifier.padding(vertical=12.dp))
                        TextButton(onClick={selected=emptySet()},enabled=selected.isNotEmpty()){Text("Очистить")}
                    }
                    if(failed)Text("Не удалось загрузить список приложений")
                    else if(apps==null)LinearProgressIndicator(Modifier.fillMaxWidth())
                    else if(rows.isEmpty())Text("Приложения не найдены")
                }
            }
            if(mode!=AppRouting.ALL)items(rows,key={it.id}){entry->
                val checked=entry.id in selected
                ListItem(headlineContent={Text(entry.title)},supportingContent={Text(entry.id)},
                    trailingContent={Checkbox(checked,null)},
                    modifier=Modifier.toggleable(checked,enabled=checked||selected.size<AppRouting.MAX,role=Role.Checkbox){
                        selected=if(it)selected+entry.id else selected-entry.id
                    })
            }
        }
        Button(onClick={save(mode,selected)},enabled=mode==AppRouting.ALL||
            (apps!=null&&missing.isEmpty()&&selected.size in 1..AppRouting.MAX),
            modifier=Modifier.fillMaxWidth().padding(vertical=12.dp)){Text("Сохранить")}
    }
}
