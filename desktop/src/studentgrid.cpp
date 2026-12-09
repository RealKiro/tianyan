#include "studentgrid.h"

#include <QMouseEvent>
#include <QSet>
#include <QStyle>
#include <QVBoxLayout>

#include "theme.h"

namespace {
constexpr int kCardWidth = 206;
constexpr int kCardHeight = 158;
} // namespace

StudentCard::StudentCard(const Student &s, QWidget *parent)
    : QFrame(parent)
{
    setObjectName(QStringLiteral("Card"));
    setProperty("selected", false);
    setFixedSize(kCardWidth, kCardHeight);
    setCursor(Qt::PointingHandCursor);

    auto *lay = new QVBoxLayout(this);
    lay->setContentsMargins(4, 4, 4, 4);
    lay->setSpacing(2);

    m_thumb = new QLabel(this);
    m_thumb->setAlignment(Qt::AlignCenter);
    m_thumb->setFixedHeight(kCardHeight - 46);
    m_thumb->setStyleSheet(QStringLiteral("background:#EDF1F6;border-radius:4px;color:#A8B0BC;"));
    m_thumb->setText(QStringLiteral("等待画面"));
    lay->addWidget(m_thumb);

    m_name = new QLabel(this);
    m_name->setObjectName(QStringLiteral("CardName"));
    lay->addWidget(m_name);

    auto *row = new QWidget(this);
    auto *rowLay = new QHBoxLayout(row);
    rowLay->setContentsMargins(0, 0, 0, 0);
    rowLay->setSpacing(4);
    m_state = new QLabel(row);
    m_state->setFixedWidth(10);
    m_meta = new QLabel(row);
    m_meta->setStyleSheet(QStringLiteral("color:#6E7682;font-size:10px;"));
    rowLay->addWidget(m_state);
    rowLay->addWidget(m_meta, 1);
    lay->addWidget(row);

    setStudent(s);
}

void StudentCard::setStudent(const Student &s)
{
    m_id = s.id;
    QString title = s.name.isEmpty() ? s.id : s.name;
    if (!s.studentId.isEmpty())
        title = QStringLiteral("%1 (%2)").arg(title, s.studentId);
    m_name->setText(title);
    m_meta->setText(QStringLiteral("%1  %2")
                        .arg(s.ip.isEmpty() ? QStringLiteral("--") : s.ip,
                             s.muted ? QStringLiteral("静音") : QStringLiteral("正常")));
    if (!s.online) {
        m_state->setStyleSheet(QStringLiteral("color:#A8B0BC;font-size:11px;"));
        m_state->setText(QStringLiteral("●"));
        m_name->setStyleSheet(QStringLiteral("color:#6E7682;"));
    } else if (s.raising) {
        m_state->setStyleSheet(QStringLiteral("color:#E6A028;font-size:11px;"));
        m_state->setText(QStringLiteral("●"));
        m_name->setStyleSheet(QStringLiteral("color:#202630;"));
    } else {
        m_state->setStyleSheet(QStringLiteral("color:#26B05C;font-size:11px;"));
        m_state->setText(QStringLiteral("●"));
        m_name->setStyleSheet(QStringLiteral("color:#202630;"));
    }
    setToolTip(QStringLiteral("%1\nIP %2\n系统 %3\nMAC %4")
                   .arg(s.name, s.ip, s.os, s.mac));
}

void StudentCard::setThumb(const QPixmap &pm)
{
    if (pm.isNull())
        return;
    m_thumb->setPixmap(pm.scaled(m_thumb->size(), Qt::KeepAspectRatio, Qt::SmoothTransformation));
    m_thumb->setText(QString());
}

void StudentCard::setSelected(bool on)
{
    if (m_selected == on)
        return;
    m_selected = on;
    setProperty("selected", on);
    style()->unpolish(this);
    style()->polish(this);
}

void StudentCard::mousePressEvent(QMouseEvent *event)
{
    if (event->button() == Qt::LeftButton)
        emit clicked(m_id);
    QFrame::mousePressEvent(event);
}

StudentGrid::StudentGrid(QWidget *parent)
    : QScrollArea(parent)
{
    setWidgetResizable(true);
    setFrameShape(QFrame::NoFrame);
    m_canvas = new QWidget(this);
    m_canvas->setObjectName(QStringLiteral("Central"));
    m_grid = new QGridLayout(m_canvas);
    m_grid->setContentsMargins(10, 10, 10, 10);
    m_grid->setHorizontalSpacing(8);
    m_grid->setVerticalSpacing(8);
    m_grid->setAlignment(Qt::AlignLeft | Qt::AlignTop);
    setWidget(m_canvas);
}

void StudentGrid::setRoster(const QVector<Student> &students)
{
    QStringList nextOrder;
    QSet<QString> alive;
    for (const Student &s : students) {
        nextOrder << s.id;
        alive.insert(s.id);
        auto it = m_cards.find(s.id);
        if (it == m_cards.end()) {
            auto *card = new StudentCard(s, m_canvas);
            connect(card, &StudentCard::clicked, this, &StudentGrid::cardClicked);
            m_cards.insert(s.id, card);
            card->setSelected(m_selected.contains(s.id));
        } else {
            (*it)->setStudent(s);
        }
    }
    for (auto it = m_cards.begin(); it != m_cards.end();) {
        if (!alive.contains(it.key())) {
            it.value()->deleteLater();
            it = m_cards.erase(it);
        } else {
            ++it;
        }
    }
    m_order = nextOrder;
    relayout();
}

void StudentGrid::setThumb(const QString &id, const QPixmap &pm)
{
    if (auto *card = m_cards.value(id))
        card->setThumb(pm);
}

void StudentGrid::setSelected(const QStringList &ids)
{
    m_selected = ids;
    for (auto it = m_cards.begin(); it != m_cards.end(); ++it)
        it.value()->setSelected(ids.contains(it.key()));
}

void StudentGrid::resizeEvent(QResizeEvent *event)
{
    QScrollArea::resizeEvent(event);
    const int usable = viewport()->width() - 20;
    const int cols = qMax(1, usable / (kCardWidth + 8));
    if (cols != m_columns) {
        m_columns = cols;
        relayout();
    }
}

void StudentGrid::relayout()
{
    // 清空布局但不销毁控件：卡片按新的列数重新摆放。
    while (QLayoutItem *item = m_grid->takeAt(0))
        delete item; // 只删除布局项，卡片本身仍归 m_cards 所有

    int row = 0;
    int col = 0;
    for (const QString &id : m_order) {
        if (auto *card = m_cards.value(id)) {
            card->setParent(m_canvas);
            m_grid->addWidget(card, row, col);
            card->show();
            if (++col >= m_columns) {
                col = 0;
                ++row;
            }
        }
    }
    m_grid->setColumnStretch(m_columns, 1);
    m_grid->setRowStretch(row + 1, 1);
}
