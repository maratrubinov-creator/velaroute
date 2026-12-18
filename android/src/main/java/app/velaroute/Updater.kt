package app.velaroute

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.PackageInfo
import android.content.pm.PackageInstaller
import android.content.pm.PackageManager
import android.os.Build
import android.os.Handler
import android.os.Looper
import org.json.JSONArray
import java.io.File
import java.io.InputStream
import java.net.HttpURLConnection
import java.net.URL
import java.security.MessageDigest
import java.util.concurrent.Executors

class UpdateException(message: String) : Exception(message)

/** Найденный выпуск: контрольная сумма берётся из ответа GitHub API, а не из скачанного файла. */
class Found(val tag: String, val assetId: Long, val size: Long, val sha256: String)

/**
 * Обновление по запросу пользователя. Приложение ничего не запрашивает само.
 * Источник один: API выпусков этого репозитория. Учётные данные не используются,
 * поэтому для закрытого репозитория проверка сообщает, что источник недоступен.
 */
object Updater {
    private const val REPO = "maratrubinov-creator/velaroute"
    private const val API = "https://api.github.com/repos/$REPO/releases?per_page=20"
    /** Подписанный APK. Неподписанный VelaRoute-Android-unsigned.apk не рассматривается. */
    const val ASSET = "VelaRoute-Android.apk"
    private const val MAX_APK = 200L shl 20
    private const val MAX_JSON = 2 shl 20
    private val tagPattern = Regex("^v(\\d{1,6})\\.(\\d{1,6})\\.(\\d{1,6})-prototype\\.(\\d{1,6})$")
    private val versionPattern = Regex("(\\d{1,6})\\.(\\d{1,6})\\.(\\d{1,6})(?:-[a-z]+\\.(\\d{1,6}))?")

    val io = Executors.newSingleThreadExecutor()
    @Volatile var message = ""
    var listener: Runnable? = null

    fun show(text: String) {
        message = text
        Handler(Looper.getMainLooper()).post { listener?.run() }
    }

    /** major, minor, patch, номер сборки. Отсутствие номера сборки считается нулём. */
    fun parse(text: String): List<Int>? {
        val m = versionPattern.find(text) ?: return null
        return (1..4).map { m.groupValues[it].toIntOrNull() ?: 0 }
    }

    fun newer(a: List<Int>, b: List<Int>): Boolean {
        for (i in 0 until 4) if (a[i] != b[i]) return a[i] > b[i]
        return false
    }

    private fun open(first: String, accept: String): HttpURLConnection {
        var url = URL(first)
        for (hop in 0..3) {
            val host = url.host
            val allowed = if (hop == 0) host == "api.github.com" else host.endsWith(".githubusercontent.com")
            if (url.protocol != "https" || !allowed) throw UpdateException("Недопустимый адрес источника")
            val c = url.openConnection() as HttpURLConnection
            c.instanceFollowRedirects = false
            c.connectTimeout = 15000
            c.readTimeout = 30000
            c.setRequestProperty("Accept", accept)
            c.setRequestProperty("User-Agent", "VelaRoute-Android")
            c.setRequestProperty("X-GitHub-Api-Version", "2022-11-28")
            val code = c.responseCode
            if (code == 301 || code == 302 || code == 303 || code == 307 || code == 308) {
                val to = c.getHeaderField("Location") ?: throw UpdateException("Пустое перенаправление")
                c.disconnect()
                url = URL(url, to)
                continue
            }
            return c
        }
        throw UpdateException("Слишком много перенаправлений")
    }

    private fun readLimited(input: InputStream, cap: Int): ByteArray {
        val out = java.io.ByteArrayOutputStream()
        val buf = ByteArray(8192)
        while (true) {
            val n = input.read(buf)
            if (n < 0) break
            out.write(buf, 0, n)
            if (out.size() > cap) throw UpdateException("Ответ источника слишком большой")
        }
        return out.toByteArray()
    }

    private fun hex(b: ByteArray) = b.joinToString("") { "%02x".format(it) }

    /** null означает, что установлена последняя версия. */
    fun check(current: String): Found? {
        val now = parse(current) ?: throw UpdateException("Не удалось определить установленную версию")
        val c = open(API, "application/vnd.github+json")
        try {
            when (c.responseCode) {
                200 -> {}
                404 -> throw UpdateException("Источник недоступен: репозиторий закрыт для приложения")
                403, 429 -> throw UpdateException("Лимит запросов GitHub. Повторите позже")
                else -> throw UpdateException("GitHub ответил кодом " + c.responseCode)
            }
            val list = JSONArray(String(readLimited(c.inputStream, MAX_JSON), Charsets.UTF_8))
            var best: Found? = null
            var bestVersion: List<Int>? = null
            var seenTag = false
            for (i in 0 until list.length()) {
                val r = list.getJSONObject(i)
                if (r.optBoolean("draft")) continue
                val tag = r.optString("tag_name")
                if (!tagPattern.matches(tag)) continue
                seenTag = true
                val v = parse(tag) ?: continue
                val assets = r.optJSONArray("assets") ?: continue
                for (j in 0 until assets.length()) {
                    val a = assets.getJSONObject(j)
                    if (a.optString("name") != ASSET) continue
                    val digest = a.optString("digest")
                    val size = a.optLong("size")
                    val id = a.optLong("id")
                    if (!digest.matches(Regex("^sha256:[0-9a-fA-F]{64}$")) || size <= 0 || size > MAX_APK || id <= 0) continue
                    if (bestVersion == null || newer(v, bestVersion)) {
                        best = Found(tag, id, size, digest.substring(7).lowercase())
                        bestVersion = v
                    }
                }
            }
            if (best == null) {
                throw UpdateException(
                    if (seenTag) "В выпусках пока нет подписанного APK" else "Выпусков Android не найдено")
            }
            return if (newer(bestVersion!!, now)) best else null
        } finally {
            c.disconnect()
        }
    }

    fun download(context: Context, f: Found, progress: (Int) -> Unit): File {
        val dir = File(context.cacheDir, "updates")
        dir.mkdirs()
        dir.listFiles()?.forEach { it.delete() }
        val file = File(dir, "update.apk")
        val c = open("https://api.github.com/repos/$REPO/releases/assets/${f.assetId}", "application/octet-stream")
        try {
            if (c.responseCode != 200) throw UpdateException("Не удалось скачать APK: код " + c.responseCode)
            val md = MessageDigest.getInstance("SHA-256")
            var total = 0L
            val buf = ByteArray(65536)
            c.inputStream.use { input ->
                file.outputStream().use { out ->
                    while (true) {
                        val n = input.read(buf)
                        if (n < 0) break
                        total += n
                        if (total > f.size) throw UpdateException("Файл больше заявленного размера")
                        md.update(buf, 0, n)
                        out.write(buf, 0, n)
                        progress((total * 100 / f.size).toInt())
                    }
                }
            }
            if (total != f.size || hex(md.digest()) != f.sha256) {
                file.delete()
                throw UpdateException("Контрольная сумма SHA-256 не совпала. Файл удалён")
            }
            return file
        } catch (e: Exception) {
            file.delete()
            throw e
        } finally {
            c.disconnect()
        }
    }

    @Suppress("DEPRECATION")
    private fun code(info: PackageInfo): Long =
        if (Build.VERSION.SDK_INT >= 28) info.longVersionCode else info.versionCode.toLong()

    @Suppress("DEPRECATION")
    private fun signers(info: PackageInfo): Set<String> {
        val raw = if (Build.VERSION.SDK_INT >= 28) info.signingInfo?.apkContentsSigners else info.signatures
        return raw?.map { hex(MessageDigest.getInstance("SHA-256").digest(it.toByteArray())) }?.toSet() ?: emptySet()
    }

    /**
     * Ранняя проверка перед установщиком: тот же пакет, версия выше, подпись как у установленного.
     * Окончательное решение всё равно принимает система. Если подпись архива не читается, проверку
     * пропускаем и полагаемся на систему, которая откажет при несовпадении.
     */
    @Suppress("DEPRECATION")
    fun verify(context: Context, file: File) {
        val pm = context.packageManager
        val flags = if (Build.VERSION.SDK_INT >= 28) PackageManager.GET_SIGNING_CERTIFICATES else PackageManager.GET_SIGNATURES
        val archive = pm.getPackageArchiveInfo(file.path, flags) ?: throw UpdateException("APK не читается")
        if (archive.packageName != context.packageName) throw UpdateException("APK другого приложения")
        val installed = pm.getPackageInfo(context.packageName, flags)
        if (code(archive) <= code(installed)) throw UpdateException("В APK не более новая версия")
        val mine = signers(installed)
        val theirs = signers(archive)
        if (mine.isNotEmpty() && theirs.isNotEmpty() && mine != theirs) throw UpdateException("Подпись APK не совпала с установленной")
    }

    const val ACTION = "app.velaroute.UPDATE_RESULT"

    fun install(context: Context, file: File) {
        val installer = context.packageManager.packageInstaller
        val params = PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_FULL_INSTALL)
        params.setAppPackageName(context.packageName)
        val id = installer.createSession(params)
        installer.openSession(id).use { session ->
            file.inputStream().use { input ->
                session.openWrite("velaroute", 0, file.length()).use { out ->
                    input.copyTo(out)
                    session.fsync(out)
                }
            }
            val intent = Intent(context, UpdateReceiver::class.java).setAction(ACTION)
            val pending = PendingIntent.getBroadcast(context, id, intent, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_MUTABLE)
            session.commit(pending.intentSender)
        }
    }
}

class UpdateReceiver : BroadcastReceiver() {
    @Suppress("DEPRECATION")
    override fun onReceive(context: Context, intent: Intent) {
        when (intent.getIntExtra(PackageInstaller.EXTRA_STATUS, -1)) {
            PackageInstaller.STATUS_PENDING_USER_ACTION -> {
                val confirm = if (Build.VERSION.SDK_INT >= 33)
                    intent.getParcelableExtra(Intent.EXTRA_INTENT, Intent::class.java)
                else intent.getParcelableExtra(Intent.EXTRA_INTENT)
                if (confirm != null) {
                    confirm.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                    context.startActivity(confirm)
                }
            }
            PackageInstaller.STATUS_SUCCESS -> Updater.show("Обновление установлено")
            else -> Updater.show("Установка не выполнена: " + (intent.getStringExtra(PackageInstaller.EXTRA_STATUS_MESSAGE) ?: "ошибка системы"))
        }
    }
}
