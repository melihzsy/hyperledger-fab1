#!/bin/bash
echo "Postman indiriliyor..."
wget https://dl.pstmn.io/download/latest/linux64 -O postman.tar.gz

echo "Postman çıkarılıyor..."
sudo tar -xzf postman.tar.gz -C /opt

echo "İndirilen arşiv temizleniyor..."
rm postman.tar.gz

echo "Sembolik link oluşturuluyor..."
sudo ln -sf /opt/Postman/Postman /usr/bin/postman

echo "Masaüstü giriş dosyası oluşturuluyor..."
sudo tee /usr/share/applications/postman.desktop > /dev/null <<EOF
[Desktop Entry]
Name=Postman
GenericName=API Development Environment
Comment=Make and view API requests and responses.
Exec=/opt/Postman/Postman
Icon=/opt/Postman/app/resources/app/assets/icon.png
Terminal=false
Type=Application
Categories=Development;
EOF

echo "Postman kurulumu tamamlandı."

sudo apt-get install python2.7
nvm install 10.15.3
nvm use 10.15.3
export PYTHON=/usr/bin/python2.7
source ~/.bashrc

cd artifacts
cd channel
chmod +x ./createArtifacts.sh

cd ..
docker-compose up -d

cd ..
chmod +x ./deployChaincode.sh
./deployChaincode.sh

cd api-1.4
npm install
npm rebuild


