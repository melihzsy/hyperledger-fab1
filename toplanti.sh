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

nodemon app.js