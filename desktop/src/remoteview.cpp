#include "remoteview.h"
#include "apiclient.h"

#include <QLabel>
#include <QPalette>
#include <QVBoxLayout>
#include <QScrollArea>
#include <QDebug>

RemoteView::RemoteView(ApiClient *api, const QString &studentId,
                       const QString &studentName, QWidget *parent)
    : QWidget(parent), m_api(api), m_id(studentId)
{
    setWindowTitle(QStringLiteral("全体遥控 · %1").arg(studentName.isEmpty() ? studentId : studentName));
    setAttribute(Qt::WA_DeleteOnClose, false);
    resize(1024, 720);
    setWindowFlags(windowFlags() | Qt::WindowMaximizeButtonHint);

    auto *layout = new QVBoxLayout(this);
    layout->setContentsMargins(0, 0, 0, 0);
    m_screen = new QLabel(this);
    m_screen->setAlignment(Qt::AlignCenter);
    m_screen->setBackgroundRole(QPalette::Dark);
    m_screen->setScaledContents(false);
    layout->addWidget(m_screen);

    // 从名册读取学生屏幕尺寸，用于坐标换算。
    for (const Student &s : api->roster()) {
        if (s.id == studentId) {
            m_sw = s.width;
            m_sh = s.height;
            break;
        }
    }
    setFocusPolicy(Qt::StrongFocus);
    setMouseTracking(true);
}

void RemoteView::setFrame(const QPixmap &pm)
{
    if (pm.isNull())
        return;
    m_frame = pm;
    if (m_sw <= 0 || m_sh <= 0) {
        m_sw = pm.width();
        m_sh = pm.height();
    }
    // 等比缩放到窗口，保持画面比例。
    const QSize target = m_frame.size().scaled(m_screen->size(), Qt::KeepAspectRatio);
    m_screen->setPixmap(m_frame.scaled(target, Qt::KeepAspectRatio, Qt::SmoothTransformation));
}

void RemoteView::resizeEvent(QResizeEvent *e)
{
    QWidget::resizeEvent(e);
    if (!m_frame.isNull())
        setFrame(m_frame);
}

QPoint RemoteView::toStudent(const QPoint &local) const
{
    if (m_frame.isNull() || m_sw <= 0 || m_sh <= 0)
        return QPoint(0, 0);
    // 计算 pixmap 在 m_screen 中的实际绘制矩形（QLabel 居中）。
    const QSize shown = m_frame.size().scaled(m_screen->size(), Qt::KeepAspectRatio);
    const int ox = (m_screen->width() - shown.width()) / 2;
    const int oy = (m_screen->height() - shown.height()) / 2;
    const QPoint inPix(local.x() - m_screen->pos().x() - ox,
                       local.y() - m_screen->pos().y() - oy);
    if (shown.width() <= 0 || shown.height() <= 0)
        return QPoint(0, 0);
    const int x = static_cast<int>(inPix.x() * double(m_sw) / shown.width());
    const int y = static_cast<int>(inPix.y() * double(m_sh) / shown.height());
    return QPoint(qBound(0, x, m_sw - 1), qBound(0, y, m_sh - 1));
}

void RemoteView::sendMouse(const QString &btn, bool down, const QPoint &local)
{
    const QPoint p = toStudent(local);
    QJsonObject in;
    in.insert(QStringLiteral("kind"), QStringLiteral("mouse"));
    in.insert(QStringLiteral("x"), p.x());
    in.insert(QStringLiteral("y"), p.y());
    in.insert(QStringLiteral("down"), down);
    in.insert(QStringLiteral("btn"), btn);
    m_api->sendInput(m_id, in);
}

void RemoteView::sendKey(const QString &code, bool down)
{
    QJsonObject in;
    in.insert(QStringLiteral("kind"), QStringLiteral("key"));
    in.insert(QStringLiteral("key"), code);
    in.insert(QStringLiteral("down"), down);
    m_api->sendInput(m_id, in);
}

void RemoteView::mouseMoveEvent(QMouseEvent *e)
{
    const QPoint p = toStudent(e->pos());
    QJsonObject in;
    in.insert(QStringLiteral("kind"), QStringLiteral("mouse"));
    in.insert(QStringLiteral("x"), p.x());
    in.insert(QStringLiteral("y"), p.y());
    m_api->sendInput(m_id, in);
    QWidget::mouseMoveEvent(e);
}

void RemoteView::mousePressEvent(QMouseEvent *e)
{
    QString btn = QStringLiteral("left");
    if (e->button() == Qt::RightButton)
        btn = QStringLiteral("right");
    else if (e->button() == Qt::MiddleButton)
        btn = QStringLiteral("middle");
    sendMouse(btn, true, e->pos());
}

void RemoteView::mouseReleaseEvent(QMouseEvent *e)
{
    QString btn = QStringLiteral("left");
    if (e->button() == Qt::RightButton)
        btn = QStringLiteral("right");
    else if (e->button() == Qt::MiddleButton)
        btn = QStringLiteral("middle");
    sendMouse(btn, false, e->pos());
}

void RemoteView::wheelEvent(QWheelEvent *e)
{
    QJsonObject in;
    in.insert(QStringLiteral("kind"), QStringLiteral("wheel"));
    in.insert(QStringLiteral("dy"), e->angleDelta().y() > 0 ? 1 : -1);
    m_api->sendInput(m_id, in);
}

// Qt key code -> browser KeyboardEvent.code name (matches the Go keyVK maps).
static QString keyName(int key)
{
    switch (key) {
    case Qt::Key_Enter:
    case Qt::Key_Return: return QStringLiteral("Enter");
    case Qt::Key_Escape: return QStringLiteral("Escape");
    case Qt::Key_Backspace: return QStringLiteral("Backspace");
    case Qt::Key_Tab: return QStringLiteral("Tab");
    case Qt::Key_Space: return QStringLiteral("Space");
    case Qt::Key_Up: return QStringLiteral("ArrowUp");
    case Qt::Key_Down: return QStringLiteral("ArrowDown");
    case Qt::Key_Left: return QStringLiteral("ArrowLeft");
    case Qt::Key_Right: return QStringLiteral("ArrowRight");
    case Qt::Key_Delete: return QStringLiteral("Delete");
    case Qt::Key_Home: return QStringLiteral("Home");
    case Qt::Key_End: return QStringLiteral("End");
    case Qt::Key_PageUp: return QStringLiteral("PageUp");
    case Qt::Key_PageDown: return QStringLiteral("PageDown");
    case Qt::Key_Control: return QStringLiteral("Control");
    case Qt::Key_Shift: return QStringLiteral("Shift");
    case Qt::Key_Alt: return QStringLiteral("Alt");
    default: break;
    }
    if (key >= Qt::Key_A && key <= Qt::Key_Z)
        return QString(QChar(static_cast<ushort>(key)));
    if (key >= Qt::Key_0 && key <= Qt::Key_9)
        return QString(QChar(static_cast<ushort>(key)));
    return QString();
}

void RemoteView::keyPressEvent(QKeyEvent *e)
{
    const QString code = keyName(e->key());
    if (!code.isEmpty())
        sendKey(code, true);
    QWidget::keyPressEvent(e);
}

void RemoteView::keyReleaseEvent(QKeyEvent *e)
{
    const QString code = keyName(e->key());
    if (!code.isEmpty())
        sendKey(code, false);
    QWidget::keyReleaseEvent(e);
}

void RemoteView::closeEvent(QCloseEvent *e)
{
    QWidget::closeEvent(e);
    emit closed();
}
