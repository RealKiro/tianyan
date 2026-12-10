#include "apiclient.h"

#include <QDateTime>
#include <QFile>
#include <QFileInfo>
#include <QHttpMultiPart>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QNetworkReply>
#include <QNetworkRequest>

namespace {
QString wsUrlFor(const QUrl &base)
{
    QUrl u = base;
    u.setScheme(QStringLiteral("ws"));
    u.setPath(QStringLiteral("/ws"));
    return u.toString();
}
} // namespace

ApiClient::ApiClient(const QUrl &base, QObject *parent)
    : QObject(parent)
    , m_base(base)
{
    if (m_base.scheme().isEmpty())
        m_base.setScheme(QStringLiteral("http"));
    if (m_base.port() == -1)
        m_base.setPort(8080);

    connect(&m_ws, &QWebSocket::textMessageReceived, this, &ApiClient::onText);
    connect(&m_ws, &QWebSocket::connected, this, [this] { setConnected(true); });
    connect(&m_ws, &QWebSocket::disconnected, this, [this] {
        setConnected(false);
        scheduleReconnect();
    });
    connect(&m_ws, &QWebSocket::errorOccurred, this, [this](QAbstractSocket::SocketError) {
        setConnected(false);
        scheduleReconnect();
    });

    m_retry.setSingleShot(true);
    m_retry.setInterval(1000);
    connect(&m_retry, &QTimer::timeout, this, [this] { start(); });

    m_infoTimer.setInterval(5000);
    connect(&m_infoTimer, &QTimer::timeout, this, &ApiClient::fetchInfo);
}

void ApiClient::start()
{
    m_started = true;
    if (m_ws.state() == QAbstractSocket::ConnectedState ||
        m_ws.state() == QAbstractSocket::ConnectingState)
        return;
    m_ws.open(QUrl(wsUrlFor(m_base)));
    if (!m_infoTimer.isActive())
        m_infoTimer.start();
    fetchInfo();
}

void ApiClient::scheduleReconnect()
{
    if (m_started && !m_retry.isActive())
        m_retry.start();
}

void ApiClient::setConnected(bool up)
{
    if (m_up == up)
        return;
    m_up = up;
    emit connectionChanged(up);
    if (up)
        fetchInfo();
}

int ApiClient::onlineCount() const
{
    int n = 0;
    for (const Student &s : m_roster)
        if (s.online)
            ++n;
    return n;
}

void ApiClient::onText(const QString &text)
{
    const QJsonObject m = QJsonDocument::fromJson(text.toUtf8()).object();
    const QString type = m.value(QStringLiteral("type")).toString();

    if (type == QLatin1String("roster")) {
        QVector<Student> next;
        const QJsonArray arr = m.value(QStringLiteral("students")).toArray();
        next.reserve(arr.size());
        for (const QJsonValue &v : arr) {
            const QJsonObject o = v.toObject();
            Student s;
            s.id = o.value(QStringLiteral("id")).toString();
            s.name = o.value(QStringLiteral("name")).toString();
            s.ip = o.value(QStringLiteral("ip")).toString();
            s.mac = o.value(QStringLiteral("mac")).toString();
            s.os = o.value(QStringLiteral("os")).toString();
            s.user = o.value(QStringLiteral("user")).toString();
            s.group = o.value(QStringLiteral("group")).toString();
            s.studentId = o.value(QStringLiteral("student_id")).toString();
            s.online = o.value(QStringLiteral("online")).toBool();
            s.muted = o.value(QStringLiteral("muted")).toBool();
            s.blacked = o.value(QStringLiteral("blacked")).toBool();
            s.locked = o.value(QStringLiteral("locked")).toBool();
            s.demoing = o.value(QStringLiteral("demoing")).toBool();
            s.exempt = o.value(QStringLiteral("exempt")).toBool();
            s.raising = o.value(QStringLiteral("raising")).toBool();
            s.volume = o.value(QStringLiteral("volume")).toInt();
            s.width = o.value(QStringLiteral("width")).toInt();
            s.height = o.value(QStringLiteral("height")).toInt();
            s.lastSeen = static_cast<qint64>(o.value(QStringLiteral("last_seen")).toDouble());
            if (!s.id.isEmpty() && !m_seen.contains(s.id))
                m_seen.insert(s.id, QDateTime::currentSecsSinceEpoch());
            next.push_back(s);
        }
        m_roster = next;

        // Drop selection of students that disappeared.
        QStringList keep;
        for (const QString &id : m_selected) {
            bool found = false;
            for (const Student &s : m_roster)
                if (s.id == id) {
                    found = true;
                    break;
                }
            if (found)
                keep << id;
        }
        m_selected = keep;
        emit rosterUpdated();
        return;
    }

    if (type == QLatin1String("frame")) {
        const QString mode = m.value(QStringLiteral("mode")).toString();
        const QString id = m.value(QStringLiteral("id")).toString();
        const QByteArray raw = QByteArray::fromBase64(m.value(QStringLiteral("jpg")).toString().toLatin1());
        if (id.isEmpty() || raw.isEmpty())
            return;
        QPixmap pm;
        if (!pm.loadFromData(raw, "JPG"))
            return;
        if (mode == QLatin1String("full")) {
            // Full-resolution frames feed the remote-control window.
            m_fullFrames.insert(id, pm);
            emit fullFrameUpdated(id);
        } else if (mode == QLatin1String("thumb")) {
            m_thumbs.insert(id, pm);
            emit thumbUpdated(id);
        }
        return;
    }

    if (type == QLatin1String("demo")) {
        const bool active = m.value(QStringLiteral("active")).toBool();
        QString source = m.value(QStringLiteral("source_name")).toString();
        if (source.isEmpty())
            source = m.value(QStringLiteral("source")).toString();
        emit demoChanged(active, source);
        return;
    }

    if (type == QLatin1String("broadcast_req")) {
        const int n = m.value(QStringLiteral("reqs")).toArray().size();
        if (n > 0) {
            emit eventText(QStringLiteral("有 %1 台学生请求广播屏幕").arg(n));
        }
        return;
    }

    if (type == QLatin1String("event") || type == QLatin1String("chat")) {
        QString from = m.value(QStringLiteral("from")).toString();
        QString body = m.value(QStringLiteral("text")).toString();
        if (!from.isEmpty())
            body = from + QStringLiteral(": ") + body;
        if (!body.isEmpty())
            emit eventText(body);
    }
}

void ApiClient::fetchInfo()
{
    QNetworkRequest req(QUrl(m_base.toString() + QStringLiteral("/api/info")));
    req.setAttribute(QNetworkRequest::CacheLoadControlAttribute, QNetworkRequest::AlwaysNetwork);
    QNetworkReply *reply = m_net.get(req);
    connect(reply, &QNetworkReply::finished, this, [this, reply] {
        reply->deleteLater();
        if (reply->error() != QNetworkReply::NoError)
            return;
        const QJsonObject o = QJsonDocument::fromJson(reply->readAll()).object();
        if (o.isEmpty())
            return;
        ServerInfo info;
        info.name = o.value(QStringLiteral("name")).toString();
        info.version = o.value(QStringLiteral("version")).toString();
        info.channel = o.value(QStringLiteral("channel")).toString();
        info.net = o.value(QStringLiteral("net")).toString();
        info.dataDir = o.value(QStringLiteral("data_dir")).toString();
        info.prerelease = o.value(QStringLiteral("prerelease")).toBool();
        info.controlPort = o.value(QStringLiteral("control_port")).toInt();
        for (const QJsonValue &v : o.value(QStringLiteral("links")).toArray()) {
            const QJsonObject l = v.toObject();
            info.links.push_back(LinkInfo{l.value(QStringLiteral("name")).toString(),
                                          l.value(QStringLiteral("kind")).toString(),
                                          l.value(QStringLiteral("ip")).toString(),
                                          l.value(QStringLiteral("cidr")).toString()});
        }
        m_info = info;
        emit infoUpdated();
    });
}

void ApiClient::toggleSelected(const QString &id)
{
    if (m_selected.contains(id))
        m_selected.removeAll(id);
    else
        m_selected << id;
    emit rosterUpdated();
}

void ApiClient::selectAll(bool on)
{
    m_selected.clear();
    if (on)
        for (const Student &s : m_roster)
            m_selected << s.id;
    emit rosterUpdated();
}

void ApiClient::clearSelection()
{
    if (m_selected.isEmpty())
        return;
    m_selected.clear();
    emit rosterUpdated();
}

void ApiClient::sendCommand(const QJsonObject &cmd, const QStringList &ids)
{
    if (m_ws.state() != QAbstractSocket::ConnectedState)
        return;
    QJsonObject envelope;
    envelope.insert(QStringLiteral("type"), QStringLiteral("cmd"));
    QJsonArray idArr;
    for (const QString &id : ids)
        idArr.append(id);
    envelope.insert(QStringLiteral("ids"), idArr);
    envelope.insert(QStringLiteral("cmd"), cmd);
    m_ws.sendTextMessage(QString::fromUtf8(QJsonDocument(envelope).toJson(QJsonDocument::Compact)));
}

void ApiClient::sendVolume(int level)
{
    level = qBound(0, level, 100);
    QJsonObject v;
    v.insert(QStringLiteral("volume"), QJsonObject{{QStringLiteral("level"), level}});
    sendCommand(v, m_selected);
}

void ApiClient::sendView(const QString &id, const QString &mode)
{
    if (m_ws.state() != QAbstractSocket::ConnectedState)
        return;
    QJsonObject o;
    o.insert(QStringLiteral("type"), QStringLiteral("view"));
    o.insert(QStringLiteral("id"), id);
    o.insert(QStringLiteral("mode"), mode);
    m_ws.sendTextMessage(QString::fromUtf8(QJsonDocument(o).toJson(QJsonDocument::Compact)));
}

void ApiClient::sendInput(const QString &id, const QJsonObject &input)
{
    if (m_ws.state() != QAbstractSocket::ConnectedState || id.isEmpty())
        return;
    QJsonObject o;
    o.insert(QStringLiteral("type"), QStringLiteral("input"));
    o.insert(QStringLiteral("id"), id);
    o.insert(QStringLiteral("input"), input);
    m_ws.sendTextMessage(QString::fromUtf8(QJsonDocument(o).toJson(QJsonDocument::Compact)));
}

void ApiClient::uploadFile(const QString &path, const QStringList &ids)
{
    QFile *file = new QFile(path);
    if (!file->open(QIODevice::ReadOnly)) {
        emit uploadFinished(false, QStringLiteral("无法读取文件：%1").arg(path));
        delete file;
        return;
    }
    QHttpMultiPart *multi = new QHttpMultiPart(QHttpMultiPart::FormDataType);

    QHttpPart filePart;
    filePart.setHeader(QNetworkRequest::ContentDispositionHeader,
                       QVariant(QStringLiteral("form-data; name=\"file\"; filename=\"%1\"")
                                    .arg(QFileInfo(path).fileName())));
    filePart.setHeader(QNetworkRequest::ContentTypeHeader, QVariant(QStringLiteral("application/octet-stream")));
    filePart.setBodyDevice(file);
    file->setParent(multi);
    multi->append(filePart);

    QHttpPart idsPart;
    idsPart.setHeader(QNetworkRequest::ContentDispositionHeader,
                      QVariant(QStringLiteral("form-data; name=\"ids\"")));
    idsPart.setBody(ids.join(QLatin1Char(',')).toUtf8());
    multi->append(idsPart);

    QNetworkRequest req(QUrl(m_base.toString() + QStringLiteral("/api/sendfile")));
    QNetworkReply *reply = m_net.post(req, multi);
    multi->setParent(reply);
    connect(reply, &QNetworkReply::finished, this, [this, reply, path] {
        reply->deleteLater();
        const bool ok = reply->error() == QNetworkReply::NoError;
        const QString msg = ok ? QStringLiteral("已分发：%1").arg(QFileInfo(path).fileName())
                               : QStringLiteral("分发失败：%1").arg(reply->errorString());
        emit uploadFinished(ok, msg);
    });
}
