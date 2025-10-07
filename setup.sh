#!/bin/bash

echo "🚀 Setting up Lab Implant & Agent Environment"
echo "============================================="

# Create necessary directories
echo "📁 Creating directories..."
mkdir -p shared-certs agent-logs implant-reports implant-reports-2

# Generate certificates if they don't exist
if [ ! -f "shared-certs/ca.pem" ]; then
    echo "🔐 Generating certificates..."
    
    # Generate CA
    openssl genrsa -out shared-certs/ca-key.pem 4096
    openssl req -new -x509 -days 365 -key shared-certs/ca-key.pem -out shared-certs/ca.pem -subj "/CN=Lab-CA"
    
    # Generate Client Certificate (for implants)
    openssl genrsa -out shared-certs/client-key.pem 4096
    openssl req -new -key shared-certs/client-key.pem -out shared-certs/client.csr -subj "/CN=lab-client"
    openssl x509 -req -days 365 -in shared-certs/client.csr -CA shared-certs/ca.pem -CAkey shared-certs/ca-key.pem -CAcreateserial -out shared-certs/client.pem
    
    # Generate Server Certificate (for agent) with SAN
    openssl genrsa -out shared-certs/server-key.pem 4096
    openssl req -new -key shared-certs/server-key.pem -out shared-certs/server.csr -subj "/CN=lab-agent"
    
    # Create extensions file for SAN
    cat > shared-certs/server_ext.cnf << EOF
[v3_req]
basicConstraints=CA:FALSE
keyUsage = nonRepudiation, digitalSignature, keyEncipherment
subjectAltName = @alt_names

[alt_names]
DNS.1 = lab-agent
DNS.2 = localhost
IP.1 = 127.0.0.1
EOF
    
    openssl x509 -req -days 365 -in shared-certs/server.csr -CA shared-certs/ca.pem -CAkey shared-certs/ca-key.pem -CAcreateserial -out shared-certs/server.pem -extensions v3_req -extfile shared-certs/server_ext.cnf
    rm shared-certs/server_ext.cnf
    
    # Cleanup
    rm shared-certs/*.csr
    
    echo "✅ Certificates generated successfully"
else
    echo "🔐 Certificates already exist"
fi

# Set proper permissions
chmod 600 shared-certs/*-key.pem
chmod 644 shared-certs/*.pem

echo ""
echo "🎯 Setup completed! You can now run:"
echo "   docker-compose up -d                    # Start agent + 1 implant"
echo "   docker-compose --profile multi-implant up -d  # Start agent + 2 implants"
echo "   docker-compose logs -f                  # View all logs"
echo "   docker-compose logs -f lab-agent        # View agent logs only"
echo ""
echo "📂 Output locations:"
echo "   - Implant reports: ./implant-reports/"
echo "   - Agent logs: ./agent-logs/"  
echo "   - Certificates: ./shared-certs/"