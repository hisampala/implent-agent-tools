# 🎯 Red Team Lab Environment - คู่มือสำหรับมือใหม่

## 🤔 **นี่คือระบบอะไร?**

นี่คือ **Lab Environment สำหรับการทดสอบ Red Team** - เป็นระบบจำลองการทำงานของ **malware/implant** ในสภาพแวดล้วมที่ปลอดภัย เพื่อใช้ในการเรียนรู้และทดสอบความปลอดภัยไซเบอร์

## 🏗️ **ระบบประกอบด้วย 2 ส่วนหลัก**

### 1. **🕵️ Implant (ตัวลับ)**
- **หน้าที่**: รวบรวมข้อมูลจากระบบเป้าหมาย
- **ทำอะไร**: 
  - เก็บข้อมูลระบบ (OS, CPU, Memory, Processes)
  - ส่งรายงานไปยัง Command & Control Server
  - ทำงานแบบเงียบๆ ในพื้นหลัง
- **เหมือน**: โปรแกรมจารกรรมที่แอบเก็บข้อมูล

### 2. **🎯 Agent Server (ศูนย์ควบคุม)**
- **หน้าที่**: รับข้อมูลจาก implants
- **ทำอะไร**:
  - รอรับรายงานจาก implants
  - บันทึกข้อมูลที่ได้รับ
  - แสดงสถิติและวิเคราะห์ข้อมูล
- **เหมือน**: ศูนย์ควบคุมของนักแฮกเกอร์

## 🔄 **กระบวนการทำงาน**

```
📱 Implant Container        🌐 Network         🖥️ Agent Container
┌─────────────────┐                          ┌─────────────────┐
│ 🔍 เก็บข้อมูล    │ ──── mTLS/8443 ────►    │ 📡 รับข้อมูล      │
│                 │                          │                 │
│ • Hostname      │                          │ 📝 บันทึก        │
│ • Processes     │                          │ • JSON Reports  │
│ • System Info   │                          │ • Logs          │
│                 │                          │                 │
│ ⏱️ ทุก 60 วินาที │                          │ 💾 เก็บไฟล์      │
└─────────────────┘                          └─────────────────┘
```

## 📁 **โครงสร้างไฟล์**

```
implent-agent-tools/
├── 🕵️ implant/              # โค้ดของตัว Implant
│   ├── main.go             # โปรแกรมเก็บข้อมูลระบบ
│   ├── Dockerfile          # สร้าง container image
│   ├── go.mod              # Go module dependencies
│   └── docker-entrypoint.sh # Startup script
│
├── 🎯 agent/               #โค้ดของ Agent Server
│   ├── main.go             # โปรแกรมรับข้อมูล
│   ├── Dockerfile          # สร้าง container image
│   ├── go.mod              # Go module dependencies
│   └── docker-entrypoint.sh # Startup script
│
├── 📊 implant-reports/     # รายงานที่ Implant สร้างเก็บไว้ใน local
│   ├── 20251007T151448Z.json
│   ├── 20251007T151548Z.json
│   └── ...
│
├── 📝 agent-logs/          # รายงานที่ Agent รับมาจาก Implant
│   ├── report_bbd553b49ce0_20251007T151448Z.json
│   ├── report_bbd553b49ce0_20251007T151548Z.json
│   └── ...
│
├── 🔐 shared-certs/        # ใบรับรองความปลอดภัย (mTLS)
│   ├── ca.pem              # Certificate Authority
│   ├── client.pem          # Client certificate
│   ├── server.pem          # Server certificate
│   └── *.key               # Private keys
│
├── 🐳 docker-compose.yml   # สั่งรัน containers ทั้งหมด
├── 🛠️ Makefile            # คำสั่งจัดการระบบ
├── ⚙️ setup.sh            # Setup script
└── 📖 README.md           # คู่มือนี้
```

## 📊 **ตัวอย่างข้อมูลที่เก็บ**

```json
{
  "timestamp": "20251007T151448Z",     // เวลาที่เก็บข้อมูล
  "hostname": "bbd553b49ce0",         // ชื่อเครื่องเป้าหมาย
  "user": "root",                     // ผู้ใช้ปัจจุบัน
  "os": "linux",                      // ระบบปฏิบัติการ
  "arch": "arm64",                    // สถาปัตยกรรม CPU
  "go_version": "go1.21.13",          // เวอร์ชัน Go
  "uptime": "7880.57s",               // เวลาที่เครื่องเปิด
  "processes": [                      // กระบวนการที่ทำงาน
    {
      "pid": 1,
      "name": "implant_lab"
    }
  ],
  "system_stats": {
    "now_local": "2025-10-07T15:14:48Z"
  }
}
```

## 🛡️ **มาตรการความปลอดภัย**

### 🔐 **Encryption**
- ใช้ **mTLS** (Mutual TLS) - การเข้ารหัสแบบสองทาง
- มีใบรับรอง (Certificate) สำหรับยืนยันตัวตน

### ⏱️ **Kill Switch**
- Implant หยุดทำงานอัตโนมัติหลัง 10 นาที
- ป้องกันไม่ให้ทำงานนานเกินไป

### 🏠 **Lab-Only**
- จำกัดการทำงานในเครือข่ายแล็บเท่านั้น
- ไม่สามารถส่งข้อมูลออกไปภายนอกได้

## 🚀 **วิธีใช้งาน (สำหรับมือใหม่)**

### 1. **Quick Start**
```bash
# เริ่มต้นระบบ
make setup
make up

# ดูการทำงาน
make logs

# หยุดระบบ
make down
```

### 2. **Manual Commands**
```bash
# เริ่มต้นระบบ
cd /Users/devpala/Desktop/project/kali/read-team-tools/implent-agent-tools
docker-compose up -d

# ดูการทำงานแบบ Real-time
docker-compose logs -f

# ตรวจสอบรายงาน
ls -la implant-reports/
ls -la agent-logs/

# หยุดระบบ
docker-compose down
```

### 3. **ตรวจสอบผลลัพธ์**
```bash
# ดูรายงานที่ Implant เก็บ (Local)
cat implant-reports/20251007T151448Z.json

# ดูรายงานที่ Agent รับมา (Network)
cat agent-logs/report_bbd553b49ce0_20251007T151448Z.json

# ดูสถานะ containers
docker ps
```

## 🛠️ **Available Make Commands**

```bash
make setup          # Setup certificates และ directories
make up             # Start all services
make down           # Stop all services
make logs           # View all logs
make logs-agent     # View agent logs only
make logs-implant   # View implant logs only
make clean          # Clean up everything
make rebuild        # Clean, rebuild และ start
make test           # Test system functionality
```

## 🎓 **เรียนรู้อะไรได้บ้าง?**

### สำหรับ **Cybersecurity**
- เข้าใจวิธีการทำงานของ malware
- เรียนรู้เทคนิค Command & Control
- ทดสอบการตรวจจับและป้องกัน

### สำหรับ **Red Team**
- ฝึกเขียน implant และ C2 server
- เข้าใจการเข้ารหัสข้อมูล
- ทดสอบการหลบหลีกการตรวจจับ

### สำหรับ **Blue Team**
- เรียนรู้ pattern ของการโจมตี
- ฝึกการวิเคราะห์ network traffic
- พัฒนาระบบตรวจจับ

## 🔧 **Technical Details**

### **Technologies Used**
- **Language**: Go 1.21
- **Containerization**: Docker & Docker Compose
- **Encryption**: mTLS (Mutual TLS)
- **Network**: Custom Docker network (192.168.100.0/24)
- **Data Format**: JSON reports

### **Network Communication**
- **Protocol**: HTTPS over TLS 1.2+
- **Port**: 8443 (Agent Server)
- **Authentication**: Client certificates
- **Encryption**: AES encryption via TLS

### **Data Collection**
- System information (OS, Architecture, Uptime)
- Process list (PID, Name)
- User context
- Timestamps and metadata

## 🧪 **ตัวอย่างการใช้งานขั้นสูง**

### **Custom Configuration**
```bash
# เปลี่ยน reporting interval
export HEARTBEAT_PERIOD=30s
docker-compose up -d

# เปลี่ยน max runtime
export MAX_RUNTIME=300s
docker-compose up -d
```

### **Manual Testing**
```bash
# Test TLS connection
openssl s_client -connect localhost:8443 -cert shared-certs/client.pem -key shared-certs/client-key.pem

# View certificates
openssl x509 -in shared-certs/server.pem -text -noout
```

## ⚠️ **ข้อควรระวัง**

### 🚨 **การใช้งานที่ถูกต้อง**
- ใช้เฉพาะในสภาพแวดล้อมแล็บ
- ไม่ใช้กับระบบจริงของผู้อื่น
- เพื่อการศึกษาและทดสอบเท่านั้น

### 🔒 **ความปลอดภัย**
- ระบบนี้มี kill switch และข้อจำกัด
- แต่ควรระวังเมื่อพัฒนาต่อ
- อย่าลืมหลักการใช้งานอย่างมีจริยธรรม

### 📋 **Legal & Ethical Use**
- ใช้เฉพาะในระบบที่คุณเป็นเจ้าของ
- ปฏิบัติตามกฎหมายท้องถิน่
- เคารพนโยบายการใช้งานและความเป็นส่วนตัว

## 🔍 **Troubleshooting**

### **Common Issues**

**1. Containers ไม่เริ่มทำงาน**
```bash
# ตรวจสอบ logs
docker-compose logs

# ตรวจสอบ certificates
ls -la shared-certs/

# Rebuild
make clean
make setup
make up
```

**2. ไม่มีการส่งข้อมูล**
```bash
# ตรวจสอบ network connectivity
docker-compose exec lab-implant ping lab-agent

# ตรวจสอบ certificate issues
docker-compose logs lab-implant | grep -i cert
```

**3. Permission Issues**
```bash
# Fix certificate permissions
chmod 644 shared-certs/*.pem
chmod 600 shared-certs/*-key.pem
```

## 🎯 **สรุป**

ระบบนี้คือ **"แล็บจำลองการโจมตีไซเบอร์"** ที่ปลอดภัย เหมาะสำหรับ:
- 🎓 นักศึกษา Cybersecurity
- 💼 Security Professionals 
- 🔍 Penetration Testers
- 🛡️ SOC Analysts

**จุดประสงค์**: เรียนรู้การทำงานของ malware และวิธีการป้องกัน ในสภาพแวดล้อมที่ควบคุมได้และปลอดภัย! 🛡️

---

## 📞 **Support & Contributing**

หากพบปัญหาหรือต้องการพัฒนาเพิ่มเติม:
- สร้าง Issue ใน repository
- ส่ง Pull Request สำหรับการปรับปรุง
- ติดตามหลักการ Responsible Disclosure

**Happy Hacking! 🔐**