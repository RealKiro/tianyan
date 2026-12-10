#include "pages.h"

#include <QCheckBox>
#include <QDateTime>
#include <QDesktopServices>
#include <QFileDialog>
#include <QFileInfo>
#include <QFormLayout>
#include <QHBoxLayout>
#include <QHeaderView>
#include <QJsonArray>
#include <QJsonObject>
#include <QLabel>
#include <QLineEdit>
#include <QMouseEvent>
#include <QPainter>
#include <QPushButton>
#include <QTableWidget>
#include <QUrl>
#include <QVBoxLayout>

#include "apiclient.h"
#include "theme.h"

namespace {
QLabel *sectionTitle(const QString &text, QWidget *parent)
{
    auto *l = new QLabel(text, parent);
    l->setObjectName(QStringLiteral("SectionTitle"));
    return l;
}

QLabel *hint(const QString &text, QWidget *parent)
{
    auto *l = new QLabel(text, parent);
    l->setObjectName(QStringLiteral("Hint"));
    l->setWordWrap(true);
    return l;
}
} // namespace

// ---------------- FilesPage ----------------

FilesPage::FilesPage(ApiClient *api, Mode mode, QWidget *parent)
    : QWidget(parent)
    , m_api(api)
    , m_mode(mode)
{
    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(16, 14, 16, 14);
    lay->setSpacing(10);

    QString title;
    QString desc;
    switch (mode) {
    case Distribute:
        title = QStringLiteral("文件分发");
        desc = QStringLiteral("选择文件后分发给选中的学生；未选中时发送给全部在线学生。");
        break;
    case Collect:
        title = QStringLiteral("文件提交");
        desc = QStringLiteral("学生提交的作业由内核接收并保存在数据目录，可直接打开查看。");
        break;
    case Share:
        title = QStringLiteral("文件共享");
        desc = QStringLiteral("共享目录中的文件对所有学生可见，适合下发课件与素材。");
        break;
    }
    lay->addWidget(sectionTitle(title, this));
    lay->addWidget(hint(desc, this));

    auto *row = new QWidget(this);
    auto *rowLay = new QHBoxLayout(row);
    rowLay->setContentsMargins(0, 0, 0, 0);
    rowLay->setSpacing(8);

    m_path = new QLineEdit(row);
    m_path->setReadOnly(true);
    m_path->setPlaceholderText(mode == Distribute ? QStringLiteral("尚未选择文件")
                                                  : QStringLiteral("内核数据目录"));
    rowLay->addWidget(m_path, 1);

    if (mode == Distribute) {
        auto *choose = new QPushButton(QStringLiteral("浏览…"), row);
        connect(choose, &QPushButton::clicked, this, &FilesPage::chooseFile);
        rowLay->addWidget(choose);

        auto *send = new QPushButton(QStringLiteral("开始分发"), row);
        send->setProperty("primary", true);
        send->setDefault(true);
        connect(send, &QPushButton::clicked, this, &FilesPage::sendFile);
        rowLay->addWidget(send);
    } else {
        auto *open = new QPushButton(QStringLiteral("打开目录"), row);
        connect(open, &QPushButton::clicked, this, &FilesPage::openDataDir);
        rowLay->addWidget(open);
    }
    lay->addWidget(row);

    m_targets = hint(QString(), this);
    lay->addWidget(m_targets);
    m_hint = hint(mode == Distribute
                      ? QStringLiteral("提示：大文件分发会占用带宽，百兆局域网建议先压缩。")
                      : QStringLiteral("提示：目录由内核维护，请勿在分发过程中移动文件。"),
                  this);
    lay->addWidget(m_hint);
    lay->addStretch(1);
}

void FilesPage::refreshTargets()
{
    if (!m_api)
        return;
    const int sel = m_api->selected().size();
    const int online = m_api->onlineCount();
    if (m_mode == Distribute) {
        m_targets->setText(sel > 0 ? QStringLiteral("目标：已选 %1 台学生").arg(sel)
                                   : QStringLiteral("目标：全部在线学生（%1 台）").arg(online));
    } else {
        m_path->setText(m_api->info().dataDir);
        m_targets->setText(QStringLiteral("当前在线 %1 台，数据目录 %2")
                               .arg(online)
                               .arg(m_api->info().dataDir));
    }
}

void FilesPage::chooseFile()
{
    const QString path = QFileDialog::getOpenFileName(this, QStringLiteral("选择要分发的文件"));
    if (!path.isEmpty())
        m_path->setText(path);
}

void FilesPage::sendFile()
{
    const QString path = m_path->text().trimmed();
    if (path.isEmpty() || !QFileInfo::exists(path)) {
        m_hint->setText(QStringLiteral("请先选择一个存在的文件。"));
        return;
    }
    QStringList ids = m_api->selected();
    m_hint->setText(QStringLiteral("正在分发 %1 …").arg(QFileInfo(path).fileName()));
    m_api->uploadFile(path, ids);
}

void FilesPage::openDataDir()
{
    const QString dir = m_api ? m_api->info().dataDir : QString();
    if (!dir.isEmpty())
        QDesktopServices::openUrl(QUrl::fromLocalFile(dir));
}

// ---------------- PolicyPage ----------------

PolicyPage::PolicyPage(ApiClient *api, QWidget *parent)
    : QWidget(parent)
    , m_api(api)
{
    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(16, 14, 16, 14);
    lay->setSpacing(10);

    lay->addWidget(sectionTitle(QStringLiteral("策略管理"), this));
    lay->addWidget(hint(QStringLiteral("策略下发到选中学生；未选中时作用于全部在线学生。"
                                       "联网控制会保留局域网与教师通道，仅阻断公网访问。"),
                        this));

    m_internet = new QCheckBox(QStringLiteral("允许访问互联网（有线 / 无线同时生效）"), this);
    m_internet->setChecked(true);
    m_input = new QCheckBox(QStringLiteral("允许教师键鼠遥控"), this);
    m_input->setChecked(true);
    m_usb = new QCheckBox(QStringLiteral("允许使用 U 盘"), this);
    m_usb->setChecked(true);

    lay->addWidget(m_internet);
    lay->addWidget(m_input);
    lay->addWidget(m_usb);

    auto *apply = new QPushButton(QStringLiteral("应用策略"), this);
    apply->setProperty("primary", true);
    connect(apply, &QPushButton::clicked, this, &PolicyPage::apply);
    auto *row = new QHBoxLayout;
    row->addWidget(apply);
    row->addStretch(1);
    lay->addLayout(row);

    lay->addWidget(hint(QStringLiteral("说明：修改联网状态需要学生端以管理员/root 权限运行，"
                                       "否则内核会返回权限错误并在状态栏提示。"),
                        this));
    lay->addStretch(1);
}

void PolicyPage::apply()
{
    if (!m_api)
        return;
    QJsonObject net;
    net.insert(QStringLiteral("allow"), m_internet->isChecked());
    m_api->sendCommand(QJsonObject{{QStringLiteral("net"), net}}, m_api->selected());

    if (!m_input->isChecked()) {
        QJsonObject lock;
        lock.insert(QStringLiteral("on"), true);
        m_api->sendCommand(QJsonObject{{QStringLiteral("lock_input"), lock}}, m_api->selected());
    }

    QJsonObject block;
    block.insert(QStringLiteral("block_usb_games"), !m_usb->isChecked());
    block.insert(QStringLiteral("apps"), QJsonArray());
    block.insert(QStringLiteral("sites"), QJsonArray());
    m_api->sendCommand(QJsonObject{{QStringLiteral("blocklist"), block}}, m_api->selected());
}

// ---------------- ReportPage ----------------

ReportPage::ReportPage(ApiClient *api, QWidget *parent)
    : QWidget(parent)
    , m_api(api)
{
    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(16, 14, 16, 14);
    lay->setSpacing(10);

    lay->addWidget(sectionTitle(QStringLiteral("课程报告"), this));
    m_summary = hint(QString(), this);
    lay->addWidget(m_summary);

    m_table = new QTableWidget(this);
    m_table->setColumnCount(5);
    m_table->setHorizontalHeaderLabels({QStringLiteral("学生"), QStringLiteral("IP"),
                                        QStringLiteral("状态"), QStringLiteral("在线起始"),
                                        QStringLiteral("分辨率")});
    m_table->horizontalHeader()->setStretchLastSection(true);
    m_table->horizontalHeader()->setSectionResizeMode(0, QHeaderView::Stretch);
    m_table->verticalHeader()->setVisible(false);
    m_table->setEditTriggers(QAbstractItemView::NoEditTriggers);
    m_table->setSelectionBehavior(QAbstractItemView::SelectRows);
    lay->addWidget(m_table, 1);
}

void ReportPage::refresh()
{
    if (!m_api || !m_table)
        return;
    const QVector<Student> &roster = m_api->roster();
    m_table->setRowCount(roster.size());
    int online = 0;
    for (int i = 0; i < roster.size(); ++i) {
        const Student &s = roster[i];
        if (s.online)
            ++online;
        auto set = [&](int col, const QString &text) {
            auto *item = m_table->item(i, col);
            if (!item) {
                item = new QTableWidgetItem;
                m_table->setItem(i, col, item);
            }
            item->setText(text);
        };
        set(0, s.name.isEmpty() ? s.id : s.name);
        set(1, s.ip);
        set(2, s.online ? QStringLiteral("在线") : QStringLiteral("离线"));
        const qint64 seen = m_api->firstSeen(s.id);
        set(3, seen > 0 ? QDateTime::fromSecsSinceEpoch(seen).toString(QStringLiteral("HH:mm:ss"))
                        : QStringLiteral("--"));
        set(4, s.width > 0 ? QStringLiteral("%1×%2").arg(s.width).arg(s.height)
                           : QStringLiteral("--"));
    }
    m_summary->setText(QStringLiteral("本节共 %1 台设备，在线 %2 台，离线 %3 台。"
                                      "完整课堂报表导出为后续版本。")
                           .arg(roster.size())
                           .arg(online)
                           .arg(roster.size() - online));
}

// ---------------- ExamPage ----------------

ExamPage::ExamPage(ApiClient *api, QWidget *parent)
    : QWidget(parent)
    , m_api(api)
{
    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(16, 14, 16, 14);
    lay->setSpacing(10);

    lay->addWidget(sectionTitle(QStringLiteral("考试"), this));
    lay->addWidget(hint(QStringLiteral("开始考试会在学生机上锁屏显示考试提示，结束后自动解除。"), this));

    auto *form = new QFormLayout;
    m_title = new QLineEdit(this);
    m_title->setText(QStringLiteral("期末考试"));
    form->addRow(QStringLiteral("考试名称"), m_title);
    lay->addLayout(form);

    auto *row = new QHBoxLayout;
    auto *start = new QPushButton(QStringLiteral("开始考试"), this);
    start->setProperty("primary", true);
    connect(start, &QPushButton::clicked, this, [this] { setExam(true); });
    auto *stop = new QPushButton(QStringLiteral("结束考试"), this);
    connect(stop, &QPushButton::clicked, this, [this] { setExam(false); });
    auto *open = new QPushButton(QStringLiteral("打开收卷目录"), this);
    connect(open, &QPushButton::clicked, this, [this] {
        if (m_api && !m_api->info().dataDir.isEmpty())
            QDesktopServices::openUrl(QUrl::fromLocalFile(m_api->info().dataDir));
    });
    row->addWidget(start);
    row->addWidget(stop);
    row->addWidget(open);
    row->addStretch(1);
    lay->addLayout(row);

    m_status = hint(QStringLiteral("当前状态：未开始"), this);
    lay->addWidget(m_status);
    lay->addWidget(hint(QStringLiteral("说明：考试界面复用锁屏通道，学生端需在线才能收到。"), this));
    lay->addStretch(1);
}

void ExamPage::setExam(bool on)
{
    if (!m_api)
        return;
    const QString title = m_title->text().trimmed().isEmpty() ? QStringLiteral("考试")
                                                             : m_title->text().trimmed();
    QJsonObject ls;
    ls.insert(QStringLiteral("on"), on);
    ls.insert(QStringLiteral("text"), on ? QStringLiteral("%1 进行中，请专注答题").arg(title)
                                         : QString());
    m_api->sendCommand(QJsonObject{{QStringLiteral("lockscreen"), ls}}, m_api->selected());
    m_status->setText(on ? QStringLiteral("当前状态：考试进行中（%1）").arg(title)
                         : QStringLiteral("当前状态：已结束"));
}

// ---------------- WhiteboardPage ----------------

WhiteboardPage::WhiteboardPage(ApiClient *api, QWidget *parent)
    : QWidget(parent), m_api(api)
{
    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(16, 14, 16, 14);
    lay->setSpacing(8);

    lay->addWidget(sectionTitle(QStringLiteral("共享白板"), this));

    auto *bar = new QHBoxLayout;
    auto addColor = [&](const QColor &c, const QString &label) {
        auto *b = new QPushButton(label, this);
        b->setFixedWidth(58);
        connect(b, &QPushButton::clicked, this, [this, c] { m_color = c; });
        bar->addWidget(b);
    };
    addColor(QColor(32, 38, 48), QStringLiteral("黑色"));
    addColor(QColor(226, 68, 68), QStringLiteral("红色"));
    addColor(QColor(22, 119, 232), QStringLiteral("蓝色"));
    auto *clear = new QPushButton(QStringLiteral("清空"), this);
    connect(clear, &QPushButton::clicked, this, [this] {
        m_strokes.clear();
        if (m_api) {
            QJsonObject stroke;
            stroke.insert(QStringLiteral("clear"), true);
            m_api->sendCommand(QJsonObject{{QStringLiteral("board_stroke"), stroke}});
        }
        update();
    });
    bar->addWidget(clear);
    bar->addStretch(1);
    bar->addWidget(hint(QStringLiteral("按住鼠标左键即可书写"), this));
    lay->addLayout(bar);

    setMinimumHeight(360);
    setAutoFillBackground(true);
}

void WhiteboardPage::paintEvent(QPaintEvent *)
{
    QPainter p(this);
    p.setRenderHint(QPainter::Antialiasing, true);
    const QRect canvas = canvasRect();
    p.fillRect(canvas, Qt::white);
    p.setPen(QPen(theme::Line, 1));
    p.drawRect(canvas);

    p.setClipRect(canvas);
    for (const Stroke &s : m_strokes) {
        if (s.points.size() < 2)
            continue;
        p.setPen(QPen(s.color, s.width, Qt::SolidLine, Qt::RoundCap, Qt::RoundJoin));
        for (int i = 1; i < s.points.size(); ++i)
            p.drawLine(s.points[i - 1], s.points[i]);
    }
}

void WhiteboardPage::mousePressEvent(QMouseEvent *event)
{
    if (event->button() != Qt::LeftButton)
        return;
    Stroke s;
    s.color = m_color;
    s.width = m_width;
    s.points.append(event->position());
    m_strokes.append(s);
    m_drawing = true;
    update();
}

void WhiteboardPage::mouseMoveEvent(QMouseEvent *event)
{
    if (!m_drawing || m_strokes.isEmpty())
        return;
    m_strokes.last().points.append(event->position());
    update();
}

void WhiteboardPage::mouseReleaseEvent(QMouseEvent *event)
{
    Q_UNUSED(event);
    if (m_drawing && !m_strokes.isEmpty())
        broadcastStroke(m_strokes.last());
    m_drawing = false;
}

QRect WhiteboardPage::canvasRect() const
{
    return rect().adjusted(16, 74, -16, -16);
}

void WhiteboardPage::broadcastStroke(const Stroke &s) const
{
    if (!m_api || s.points.size() < 2)
        return;
    const QRect c = canvasRect();
    if (c.width() <= 0 || c.height() <= 0)
        return;

    QJsonArray points;
    for (const QPointF &pt : s.points) {
        QJsonArray xy;
        // 归一化到 0..1，学生端按各自分辨率还原，保证不同屏幕画得一样。
        xy.append((pt.x() - c.left()) / double(c.width()));
        xy.append((pt.y() - c.top()) / double(c.height()));
        points.append(xy);
    }
    QJsonObject stroke;
    stroke.insert(QStringLiteral("seq"), ++m_seq);
    stroke.insert(QStringLiteral("color"), s.color.name());
    stroke.insert(QStringLiteral("width"), s.width);
    stroke.insert(QStringLiteral("points"), points);
    m_api->sendCommand(QJsonObject{{QStringLiteral("board_stroke"), stroke}});
}
