#include "volumeslider.h"

#include <QMouseEvent>
#include <QPainter>
#include <QPainterPath>

#include "theme.h"

namespace {
constexpr int kTextWidth = 40; // 右侧百分比文字预留宽度
constexpr int kTrackHeight = 6;
constexpr int kKnobRadius = 7;
constexpr int kMargin = 6;
} // namespace

VolumeSlider::VolumeSlider(QWidget *parent)
    : QSlider(Qt::Horizontal, parent)
{
    setRange(0, 100);
    setValue(60);
    setMinimumHeight(24);
    setCursor(Qt::PointingHandCursor);
    setFocusPolicy(Qt::NoFocus);
    setStyleSheet(QStringLiteral("background: transparent;"));
}

void VolumeSlider::applyPosition(int x)
{
    const int usable = width() - kTextWidth - 2 * kMargin;
    if (usable <= 0)
        return;
    const int clamped = qBound(0, x - kMargin, usable);
    const int value = qRound(100.0 * clamped / usable);
    if (value != this->value())
        setValue(value);
}

void VolumeSlider::mousePressEvent(QMouseEvent *event)
{
    if (event->button() != Qt::LeftButton) {
        QSlider::mousePressEvent(event);
        return;
    }
    setSliderDown(true);
    applyPosition(static_cast<int>(event->position().x()));
    event->accept();
}

void VolumeSlider::mouseMoveEvent(QMouseEvent *event)
{
    if (!isSliderDown()) {
        QSlider::mouseMoveEvent(event);
        return;
    }
    applyPosition(static_cast<int>(event->position().x()));
    event->accept();
}

void VolumeSlider::mouseReleaseEvent(QMouseEvent *event)
{
    if (event->button() == Qt::LeftButton) {
        applyPosition(static_cast<int>(event->position().x()));
        setSliderDown(false);
        event->accept();
        return;
    }
    QSlider::mouseReleaseEvent(event);
}

void VolumeSlider::paintEvent(QPaintEvent *)
{
    QPainter p(this);
    p.setRenderHint(QPainter::Antialiasing, true);

    const int usable = width() - kTextWidth - 2 * kMargin;
    if (usable <= 0)
        return;

    const int cy = height() / 2;
    const QRectF track(kMargin, cy - kTrackHeight / 2.0, usable, kTrackHeight);
    QPainterPath trackPath;
    trackPath.addRoundedRect(track, kTrackHeight / 2.0, kTrackHeight / 2.0);
    p.fillPath(trackPath, theme::Line);

    const qreal ratio = (value() - minimum()) / qreal(qMax(1, maximum() - minimum()));
    const qreal filled = usable * ratio;
    if (filled > 0.5) {
        QRectF fill(track.left(), track.top(), filled, track.height());
        QPainterPath fillPath;
        fillPath.addRoundedRect(fill, kTrackHeight / 2.0, kTrackHeight / 2.0);
        p.fillPath(fillPath, theme::Blue);
    }

    const QPointF knob(track.left() + filled, cy);
    p.setPen(QPen(theme::Blue, 2));
    p.setBrush(Qt::white);
    p.drawEllipse(knob, kKnobRadius, kKnobRadius);

    p.setPen(theme::TextSub);
    QFont f = font();
    f.setPointSizeF(8.5);
    p.setFont(f);
    const QRect textRect(width() - kTextWidth, 0, kTextWidth - 4, height());
    p.drawText(textRect, Qt::AlignRight | Qt::AlignVCenter, QStringLiteral("%1%").arg(value()));
}
