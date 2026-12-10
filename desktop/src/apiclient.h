// 与 Go 内核通信的客户端：WebSocket 实时名册 + HTTP 文件分发/信息查询。
#pragma once

#include <QHash>
#include <QJsonObject>
#include <QNetworkAccessManager>
#include <QObject>
#include <QPixmap>
#include <QTimer>
#include <QUrl>
#include <QVector>
#include <QWebSocket>

struct Student {
    QString id;
    QString name;
    QString ip;
    QString mac;
    QString os;
    QString user;
    QString group;
    QString studentId;
    bool online = false;
    bool muted = false;
    bool blacked = false;
    bool locked = false;
    bool demoing = false;
    bool exempt = false;
    bool raising = false;
    int volume = 0;
    int width = 0;
    int height = 0;
    qint64 lastSeen = 0;
};

struct LinkInfo {
    QString name;
    QString kind; // wired / wireless / other
    QString ip;
    QString cidr;
};

struct ServerInfo {
    QString name;
    QString version;
    QString channel;
    QString net;
    QString dataDir;
    bool prerelease = false;
    int controlPort = 0;
    QVector<LinkInfo> links;
};

class ApiClient : public QObject {
    Q_OBJECT

public:
    explicit ApiClient(const QUrl &base, QObject *parent = nullptr);

    void start();

    const QVector<Student> &roster() const { return m_roster; }
    const ServerInfo &info() const { return m_info; }
    QPixmap thumb(const QString &id) const { return m_thumbs.value(id); }
    QPixmap fullFrame(const QString &id) const { return m_fullFrames.value(id); }
    qint64 firstSeen(const QString &id) const { return m_seen.value(id); }

    bool connected() const { return m_up; }
    QStringList selected() const { return m_selected; }
    int onlineCount() const;

    void toggleSelected(const QString &id);
    void selectAll(bool on);
    void clearSelection();

    void sendCommand(const QJsonObject &cmd, const QStringList &ids = {});
    void sendVolume(int level);
    void sendView(const QString &id, const QString &mode);
    void sendInput(const QString &id, const QJsonObject &input);
    void uploadFile(const QString &path, const QStringList &ids);

signals:
    void rosterUpdated();
    void thumbUpdated(const QString &id);
    void fullFrameUpdated(const QString &id);
    void infoUpdated();
    void demoChanged(bool active, const QString &sourceName);
    void eventText(const QString &text);
    void connectionChanged(bool up);
    void uploadFinished(bool ok, const QString &message);

private:
    void onText(const QString &text);
    void fetchInfo();
    void scheduleReconnect();
    void setConnected(bool up);

    QUrl m_base;
    QWebSocket m_ws;
    QTimer m_retry;
    QTimer m_infoTimer;
    QNetworkAccessManager m_net;

    QVector<Student> m_roster;
    QHash<QString, QPixmap> m_thumbs;
    QHash<QString, QPixmap> m_fullFrames;
    QHash<QString, qint64> m_seen;
    ServerInfo m_info;
    QStringList m_selected;
    bool m_up = false;
    bool m_started = false;
};
