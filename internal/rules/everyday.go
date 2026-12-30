package rules

import (
	"strings"

	"github.com/pritam-ago/unbotch/internal/checks"
)

// everyday are errors people meet with the services and tools a project uses, whatever its
// language: git, Docker builds, databases, queues, AI libraries, package managers. Each names what
// the message leaves out. They come after each language's own rules, which can check more.
var everyday = []says{
	// ---- git ----
	{re: rx(`(?s)! \[rejected\][^\n]*\((?:non-fast-forward|fetch first)\)`), say: "git didn't push: the branch on the server has commits that you don't have here", try: "get them first: git pull --rebase, then push again. Don't use --force on a branch others use: it deletes their commits there"},
	{re: rx(`(?s)! \[remote rejected\][^\n]*\(([^)\n]+)\)`), say: "the server refused the push: ${1}", try: "a protected branch takes changes through a pull request: push to a branch of your own, and open one"},
	{re: rx(`src refspec (\S+) does not match any`), say: "there's no branch called ${1} here to push, or it has no commit yet", try: "git branch shows the name of yours (main and master are often mixed up). With no commit yet: git add, then git commit"},
	{re: rx(`fatal: refusing to merge unrelated histories`), say: "the two branches have no commit in common, so git won't merge them by itself", try: "this happens when a repository made on GitHub with a README meets one made here. If they do belong together: git pull --allow-unrelated-histories"},
	{re: rx(`(?m)^fatal: not a git repository`), say: "this folder isn't in a git repository", try: "go to the project's folder, or make one here with git init. A project downloaded as a ZIP has no repository: use git clone"},
	{re: rx(`fatal: remote origin already exists|error: remote origin already exists`), say: "this repository already has a remote called origin", try: "git remote -v shows its address. To change it: git remote set-url origin, and the new address"},
	{re: rx(`fatal: '?origin'? does not appear to be a git repository|fatal: No configured push destination`), say: "this repository has no remote to talk to", try: "add it: git remote add origin, and the repository's address"},
	{re: rx(`(?s)Please tell me who you are|empty ident name|Author identity unknown`), say: "git doesn't know your name and email yet, and each commit carries them", try: "git config --global user.name \"Your Name\", and git config --global user.email \"you@example.com\""},
	{re: rx(`(?m)^CONFLICT \([^)\n]+\): (?:Merge conflict in (\S+))?`), say: "git couldn't merge by itself: both sides changed the same lines ${1}", try: "open the files git status lists as unmerged, keep what's right between <<<<<<< and >>>>>>>, then git add them and commit. To undo the merge: git merge --abort"},
	{re: rx(`Your local changes to the following files would be overwritten by (\w+)`), say: "git stopped before ${1} would overwrite changes that you haven't committed", try: "commit them, or put them aside with git stash, and take them back after with git stash pop"},
	{re: rx(`The following untracked working tree files would be overwritten by (\w+)`), say: "git stopped: files here that it doesn't track have the same names as files ${1} would bring", try: "move those files somewhere else, or commit them, then try again"},
	{re: rx(`detected dubious ownership in repository at '([^']+)'`), say: "git won't use ${1}: another user owns the folder", try: "if you trust it: git config --global --add safe.directory ${1}. In a container, a mounted folder has the owner it has outside"},
	{re: rx(`Unable to create '([^']+index\.lock)': File exists`), say: "git left a lock file, because another git command still runs or one was stopped halfway", try: "close editors and terminals that use this repository. If no git runs, delete ${1}"},
	{re: rx(`(?:File|remote: error: File) (\S+) is ([\d.]+ MB); this exceeds GitHub's file size limit`), say: "GitHub takes no file over 100 MB, and ${1} has ${2}", try: "deleting it in a new commit isn't enough, since the old commit still has it. If that commit isn't pushed: git reset --soft to the one before, leave the file out and add it to .gitignore. For files that must be there: Git LFS"},
	{re: rx(`Support for password authentication was removed|fatal: Authentication failed for '(https?://[^']+)'`), say: "the server didn't accept the login: GitHub and others take a token, not your account's password", try: "log in with gh auth login, or use a personal access token as the password. Or switch the remote to SSH"},
	{re: rx(`remote: Repository not found`), say: "there's no such repository, or this login may not see it", try: "check the address (git remote -v). A private repository answers the same to someone without access"},
	{re: rx(`fatal: couldn't find remote ref (\S+)`), say: "the server has no branch called ${1}", try: "git ls-remote --heads origin lists those it has"},
	{re: rx(`error: pathspec '([^']+)' did not match any file\(?s?\)? known to git`), say: "git knows no branch or file called ${1}", try: "for a branch that's new on the server: git fetch first. git branch -a lists them all"},
	{re: rx(`(?:error: RPC failed; |fatal: )(?:curl \d+ |the remote end hung up unexpectedly|early EOF)`), say: "the connection broke while git was moving data", try: "try again. When it's a big repository: git clone --depth 1 gets only the newest version"},
	{re: rx(`error: failed to push some refs to`), say: "git didn't push, and the lines above say why", try: "often the server has commits you don't have: git pull --rebase, then push again"},

	// ---- Docker and compose ----
	{re: rx(`exec (?:user process caused: |/?\S+: )?exec format error|exec format error`), say: "the program was built for another kind of processor than this machine has", try: "Apple and other ARM computers use arm64, most servers amd64. For an image: docker build --platform linux/amd64 (or linux/arm64). For a script: its first line has to be #!/bin/sh or the like"},
	{re: rx(`failed to (?:compute cache key|calculate checksum)[^\n]*?"?(/[^\s":]*)"?: not found`), say: "the Dockerfile copies ${1}, and it isn't in the folder Docker builds from", try: "paths in COPY count from the folder given to docker build, not from the Dockerfile. Check the name, and that .dockerignore doesn't leave it out"},
	{re: rx(`(?m)COPY failed: (?:file not found in build context|stat )[^\n]*?([\w./-]+): (?:file does not exist|no such file)`), say: "the Dockerfile copies ${1}, and it isn't in the folder Docker builds from", try: "paths in COPY count from the folder given to docker build, not from the Dockerfile. Check the name, and that .dockerignore doesn't leave it out"},
	{re: rx(`failed to read dockerfile: open (\S+): no such file`), say: "Docker found no ${1} in the folder it was given", try: "run docker build in the folder that has it, or name it with -f"},
	{re: rx(`manifest for (\S+) not found: manifest unknown|docker\.io/(\S+): not found`), say: "there's no image ${1}${2}: the name exists, or did, but not this tag", try: "look at the tags on the image's page on Docker Hub, and change the tag"},
	{re: rx(`(?s)toomanyrequests: You have reached your (?:unauthenticated )?pull rate limit`), say: "Docker Hub allows only so many downloads an hour, and this network used them up", try: "docker login (a free account has a higher limit), or wait and try again"},
	{re: rx(`service "([\w.-]+)" is not running`), say: "the compose service ${1} isn't running, so nothing can be run inside it", try: "start it: docker compose up -d ${1}. If it stops again right away, docker compose logs ${1} says why"},
	{re: rx(`dependency failed to start: container (\S+) (?:is unhealthy|exited \((\d+)\))`), say: "a service waits for the container ${1}, which didn't get healthy", try: "docker logs ${1} says why. If it only needs longer: raise start_period or retries in its healthcheck"},
	{re: rx(`network (\S+) declared as external, but could not be found`), say: "the compose file uses the network ${1}, made outside it, and it doesn't exist", try: "make it: docker network create ${1}"},
	{re: rx(`external volume "([^"]+)" not found`), say: "the compose file uses the volume ${1}, made outside it, and it doesn't exist", try: "make it: docker volume create ${1}"},
	{re: rx(`services\.([\w.-]+) (?:Additional property (\S+) is not allowed|additional properties '([^']+)' not allowed)`), say: "the compose file has ${2}${3} under the service ${1}, and compose doesn't know it", try: "check its spelling and how far it's indented"},
	{re: rx(`undefined (volume|network) (\S+): invalid compose project|service "[^"]+" refers to undefined (volume|network) (\S+?):`), say: "the compose file uses the ${1}${3} ${2}${4} without listing it", try: "add it at the bottom of the file, under ${1}${3}s:"},
	{re: rx(`env file (\S+) not found`), say: "the compose file reads settings from ${1}, and it isn't there", try: "copy the project's sample (.env.example or the like) to that name and fill it in"},
	{re: rx(`could not select device driver "nvidia" with capabilities|unknown or invalid runtime name: nvidia`), say: "the container asks for an NVIDIA GPU, and Docker can't give it one here", try: "with such a GPU: install the NVIDIA Container Toolkit, and restart Docker. Without: take the gpus or deploy.resources part out, and use the image's CPU version"},
	{re: rx(`executor failed running \[([^\]\n]+)\]: exit code: (\d+)|process "([^"\n]+)" did not complete successfully: exit code: (\d+)`), say: "a step of the Dockerfile failed: ${1}${3} ended with ${2}${4}", fix: dockerStep},
	{re: rx(`failed to solve: (?:rpc error: [^\n]*?desc = )?dockerfile parse error[^\n]*?line (\d+): ([^\n]+)`), say: "Docker can't read line ${1} of the Dockerfile: ${2}"},
	{re: rx(`no space left on device[^\n]*(?:docker|overlay2|containerd)|(?:docker|overlay2|containerd)[^\n]*no space left on device`), say: "Docker's disk is full", try: "docker system df shows what takes the space. docker builder prune empties the build cache; docker system prune also takes stopped containers and unused images away"},

	// ---- Kubernetes, Terraform, clouds ----
	{re: rx(`The connection to the server (\S+) was refused - did you specify the right host or port`), say: "kubectl can't reach a cluster at ${1}", try: "start your local one (Docker Desktop's Kubernetes, minikube start, kind create cluster), or choose another: kubectl config get-contexts, then use-context"},
	{re: rx(`CrashLoopBackOff`), say: "a container keeps stopping, and Kubernetes keeps starting it again", try: "its own output says why: kubectl logs, the pod's name, and --previous. kubectl describe pod shows the exit code: 137 is out of memory"},
	{re: rx(`ImagePullBackOff|ErrImagePull`), say: "Kubernetes can't download a container's image", try: "kubectl describe pod names the image and the reason: a wrong name or tag, or a private registry without imagePullSecrets. For an image built here: load it into the cluster (minikube image load, kind load docker-image)"},
	{re: rx(`Error acquiring the state lock`), say: "another Terraform run holds the lock on the state, or one was stopped halfway", try: "wait for it to end. Only when you're sure none runs: terraform force-unlock, and the ID in the message"},
	{re: rx(`Error: (?:Could not load plugin|Inconsistent dependency lock file|Required plugins are not installed)|Module not installed|Backend initialization required`), say: "Terraform hasn't downloaded what this configuration needs", try: "run terraform init in this folder"},
	{re: rx(`Unable to locate credentials|NoCredentialsError|Could not load credentials from any providers|NoCredentialProviders`), say: "the AWS library found no login on this machine", try: "aws configure, or aws sso login. Or set AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY and AWS_REGION. For a local stand-in like LocalStack, any words do as keys"},
	{re: rx(`ExpiredToken(?:Exception)?|The security token included in the request is expired`), say: "the AWS login has run out", try: "log in again: aws sso login, or get new keys"},
	{re: rx(`You must specify a region|Missing region in config|Region is missing`), say: "the AWS library doesn't know which region to use", try: "set AWS_REGION, for example us-east-1, or run aws configure"},
	{re: rx(`Your default credentials were not found|Could not (?:load|automatically determine) (?:the default )?credentials`), say: "Google Cloud's library found no login on this machine", try: "gcloud auth application-default login, or set GOOGLE_APPLICATION_CREDENTIALS to a service account's JSON file"},

	// ---- databases and queues ----
	{re: rx(`NOAUTH Authentication required`), say: "Redis wants a password, and the app gave none", try: "put it in the address: redis://:password@localhost:6379. The server's own is after requirepass in redis.conf, or in the compose file"},
	{re: rx(`WRONGPASS invalid username-password pair`), say: "Redis refused the password", try: "compare it with requirepass in redis.conf, or in the compose file"},
	{re: rx(`ERR AUTH <password> called without any password configured|Client sent AUTH, but no password is set`), say: "the app sends Redis a password, and this Redis has none", try: "take the password out of the app's settings, or give Redis one with requirepass"},
	{re: rx(`MISCONF Redis is configured to save RDB snapshots`), say: "Redis can't write its data to disk, so it takes no more changes", try: "look at Redis's own log: most often the disk is full, or its folder belongs to another user"},
	{re: rx(`WRONGTYPE Operation against a key holding the wrong kind of value`), say: "a Redis key holds another kind of value than this command works on", try: "TYPE and the key's name shows which. An older version of the app may have left it"},
	{re: rx(`READONLY You can't write against a read only replica`), say: "the app writes to a Redis copy (replica), which only answers reads", try: "point it at the primary"},
	{re: rx(`ERR unknown command '?` + "`?" + `([\w.]+)`), say: "this Redis doesn't know the command ${1}: it's too old, or lacks a module", try: "JSON., FT. and the like come with Redis 8, or the image redis/redis-stack"},
	{re: rx(`SASL: SCRAM-SERVER-FIRST-MESSAGE: client password must be a string`), say: "the app gave PostgreSQL no password: the setting it comes from is empty or missing", try: "check the password's name in .env, and that .env is loaded before the connection is made"},
	{re: rx(`(?:The server does not support SSL connections|server does not support SSL, but SSL was required)`), say: "the app asks for an encrypted connection, and this PostgreSQL doesn't offer one", try: "for a database on your own computer, turn it off: sslmode=disable in the address, or ssl: false"},
	{re: rx(`no pg_hba\.conf entry for host "([^"]+)", user "([^"]+)", database "([^"]+)", (?:no encryption|SSL off)`), say: "PostgreSQL only takes encrypted connections from here, for user ${2} and database ${3}", try: "turn it on: sslmode=require at the end of the address, or ssl in the driver's settings"},
	{re: rx(`no pg_hba\.conf entry for host "([^"]+)", user "([^"]+)", database "([^"]+)"`), say: "PostgreSQL doesn't allow user ${2} to connect to ${3} from ${1}", try: "add a line for it to the server's pg_hba.conf, then reload the server"},
	{re: rx(`(?:FATAL|error): +(?:sorry, too many clients already|remaining connection slots are reserved)`), say: "PostgreSQL has no connection left to give: the app opens more than it closes, or several copies of it run", try: "use one pool for the whole app, not one for each request. With hot reload, keep it in a global"},
	{re: rx(`database files are incompatible with server|The data directory was initialized by PostgreSQL version (\d+)`), say: "the data was made by another PostgreSQL version than this one, and a server only reads its own", try: "use the image of the version that made it (postgres:${1}), or dump the data there and load it here. Only if nothing in it matters, remove the volume"},
	{re: rx(`Database is uninitialized and superuser password is not specified`), say: "the PostgreSQL container was given no password for its first start", try: "set POSTGRES_PASSWORD for it, in the compose file or .env"},
	{re: rx(`Database is uninitialized and password option is not specified`), say: "the MySQL container was given no password for its first start", try: "set MYSQL_ROOT_PASSWORD for it, in the compose file or .env"},
	{re: rx(`duplicate key value violates unique constraint "([^"]+)"`), say: "a row with that value is already in the table: ${1} allows it once", try: "the DETAIL line names the value. If a seed or a setup script ran twice, it needs an empty database, or ON CONFLICT DO NOTHING"},
	{re: rx(`E11000 duplicate key error collection: (\S+) index: (\S+)`), say: "MongoDB already has a document with that value: the index ${2} of ${1} allows it once", try: "the dup key at the end of the message names it. For a null: the field is missing in several documents, and the index has to be sparse"},
	{re: rx(`violates foreign key constraint "([^"]+)"`), say: "the row points at another one that doesn't exist, or that others still point at: ${1}", try: "the DETAIL line names it. Add the row it points at first, or delete those that use it first"},
	{re: rx(`null value in column "([^"]+)"[^\n]* violates not-null constraint`), say: "the column ${1} must have a value, and the row has none", try: "give it one, or a default in the table"},
	{re: rx(`column "?([\w.]+)"? (?:of relation "(\w+)" )?does not exist`), say: "the table has no column ${1}", try: "the code is newer than the database: run the project's migrations. In SQL typed by hand, a name with capitals needs double quotes, and text single ones"},
	{re: rx(`Unknown column '([^']+)' in`), say: "the table has no column ${1}", try: "the code is newer than the database: run the project's migrations"},
	{re: rx(`no such column: ([\w.]+)`), say: "the table has no column ${1}", try: "the code is newer than the database file: run the project's migrations"},
	{re: rx(`(?:SQLITE_BUSY|sqlite3\.OperationalError|OperationalError\)?)[^\n]*database is locked`), say: "another program, or another part of this one, is writing to the SQLite file", try: "close what has it open (a database viewer, a second copy of the app). For a server with many writers: journal_mode=WAL and a longer timeout"},
	{re: rx(`unable to open database file`), say: "SQLite can't open or make its file", try: "the folder it's in has to exist and be yours to write in. A relative path counts from the folder the program is started in"},
	{re: rx(`(?i)(?:not authorized on (\S+) to execute command|command \w+ requires authentication)`), say: "MongoDB is running with logins on, and this connection has none that may do this", try: "put the user in the address, and where it was made: mongodb://user:password@localhost:27017/db?authSource=admin"},
	{re: rx(`Transaction numbers are only allowed on a replica set member or mongos|This MongoDB deployment does not support retryable writes|needs to be run as a replica set`), say: "the app uses transactions, and MongoDB only has those in a replica set", try: "on your own computer, one server is enough: start mongod with --replSet rs0, then run rs.initiate() once in mongosh"},
	{re: rx(`(?:Lost connection to MySQL server at|MySQL server has gone away)`), say: "the MySQL server closed the connection", try: "right after it starts, it may still be setting itself up: wait and try again. Later, it's a query too big (max_allowed_packet) or a connection left idle"},
	{re: rx(`Public Key Retrieval is not allowed`), say: "MySQL 8's login needs the server's key, and the Java driver won't ask for it by itself", try: "on your own computer, add allowPublicKeyRetrieval=true&useSSL=false to the JDBC address"},
	{re: rx(`No suitable driver found for (jdbc:\w+)`), say: "Java has no driver for ${1} addresses", try: "add the database's JDBC driver to pom.xml or build.gradle, and check how the address begins"},
	{re: rx(`ACCESS_REFUSED - Login was refused using authentication mechanism`), say: "RabbitMQ refused the login", try: "guest/guest only works from the same machine, so not from another container: make a user with RABBITMQ_DEFAULT_USER and RABBITMQ_DEFAULT_PASS"},
	{re: rx(`PRECONDITION_FAILED - inequivalent arg '([^']+)' for (queue|exchange) '([^']+)'`), say: "RabbitMQ already has the ${2} ${3}, made with another ${1}", try: "make both sides say the same, or delete the ${2} (in the web page on port 15672) and let the app make it again"},
	{re: rx(`NOT_FOUND - no (queue|exchange) '([^']+)'`), say: "RabbitMQ has no ${1} called ${2}", try: "start the part that makes it first, or declare it in this one too"},
	{re: rx(`kombu\.exceptions\.OperationalError|consumer: Cannot connect to ([^\s:]+://\S+?):`), say: "Celery can't reach its broker, the Redis or RabbitMQ that carries the tasks", try: "start it, and check the broker address in the settings (CELERY_BROKER_URL or broker_url)"},
	{re: rx(`UNKNOWN_TOPIC_OR_PART|UnknownTopicOrPartition|This server does not host this topic-partition`), say: "Kafka has no such topic", try: "make it: kafka-topics.sh --create --topic, its name, and --bootstrap-server localhost:9092"},
	{re: rx(`(?i)(?:NoBrokersAvailable|kafka: client has run out of available brokers|Connection to node -?\d+ \([^)]*\) could not be established)`), say: "no Kafka server answers at the address the app has", try: "start Kafka, and check bootstrap servers. From outside Docker, its advertised.listeners must name localhost, not the container"},
	{re: rx(`max virtual memory areas vm\.max_map_count \[(\d+)\] is too low`), say: "Elasticsearch or OpenSearch needs a higher system limit (vm.max_map_count) than the ${1} here", try: "sudo sysctl -w vm.max_map_count=262144. With Docker Desktop on Windows, run it inside WSL"},
	{re: rx(`product_not_supported|The client noticed that the server is not (?:Elasticsearch|a supported distribution of Elasticsearch)|UnsupportedProductError`), say: "the official Elasticsearch client only talks to Elasticsearch, and this server is something else, like OpenSearch, or an old version", try: "use the client made for the server you run (opensearch-py, @opensearch-project/opensearch)"},
	{re: rx(`cluster_block_exception[^\n]*(?:read-only|flood-stage)|FORBIDDEN/12/index read-only`), say: "Elasticsearch stopped taking changes because its disk is nearly full", try: "free some space: it takes writes again by itself, in version 7.4 and later"},
	{re: rx(`index_not_found_exception[^\n]*?no such index \[([^\]]+)\]`), say: "Elasticsearch has no index called ${1}", try: "run the project's indexing or setup step first"},
	{re: rx(`NoSuchBucket|The specified bucket does not exist`), say: "the storage has no bucket with that name", try: "make it once: aws s3 mb s3://name (with --endpoint-url for a local S3), and check the name in the settings"},
	{re: rx(`SignatureDoesNotMatch|InvalidAccessKeyId`), say: "the storage server refused the access key or its secret", try: "compare both with the server's own. For a local S3, the endpoint setting must point at it, not at Amazon"},

	// ---- AI ----
	{re: rx(`(?:CUDA|MPS backend|HIP) out of memory|torch\.(?:cuda\.)?OutOfMemoryError|CUDA_ERROR_OUT_OF_MEMORY|failed to allocate memory on device|ResourceExhaustedError: (?:Out of memory|OOM)`), say: "the graphics card (GPU) ran out of memory", try: "a smaller batch size helps first. Then a smaller or quantized model (4-bit), a shorter context, or torch.no_grad() when it isn't training. nvidia-smi shows what else uses the card"},
	{re: rx(`Torch not compiled with CUDA enabled`), say: "this PyTorch is the version without GPU support, and the code asks for cuda", try: "with an NVIDIA card: install the CUDA version, with the command from pytorch.org/get-started. Without one: device = \"cuda\" if torch.cuda.is_available() else \"cpu\""},
	{re: rx(`Found no NVIDIA driver on your system|No CUDA GPUs are available|Attempting to deserialize object on a CUDA device but torch\.cuda\.is_available\(\) is False|Failed to initialize NVML`), say: "the code asks for an NVIDIA GPU, and there's none here that PyTorch can use", try: "run it on the CPU: device=\"cpu\", and torch.load(..., map_location=\"cpu\") for a saved model. If the machine has such a card, install its driver: nvidia-smi must work first"},
	{re: rx(`Expected all tensors to be on the same device, but found at least two devices, (\S+) and (\S+?)[!\s]`), say: "part of the data is on ${1} and part on ${2}, and PyTorch can't mix them", try: "move the model and every input to the same place: model.to(device), and x = x.to(device)"},
	{re: rx(`mat1 and mat2 shapes cannot be multiplied \((\w+) and (\w+)\)`), say: "a layer got data of the wrong size: ${1} doesn't fit ${2}", try: "the last number of the first has to equal the first number of the second. Print x.shape before that layer, and set its input size to it"},
	{re: rx(`(?:Weights only load failed|WeightsUnpickler error)`), say: "since PyTorch 2.6, torch.load only reads plain weights, and this file holds more", try: "only if you trust where the file is from, since loading it can run code: torch.load(path, weights_only=False)"},
	{re: rx(`A module that was compiled using NumPy 1\.x cannot be run in\s+NumPy (\S+)|numpy\.dtype size changed, may indicate binary incompatibility|numpy\.core\.multiarray failed to import|_ARRAY_API not found`), say: "a package here was built for another NumPy than the one installed", try: "the quick way: pip install \"numpy<2\". The lasting one: newer versions of the packages that use it (pandas, scipy, torch, opencv-python)"},
	{re: rx("(?:module 'numpy' has no attribute '|`np\\.)(bool|int|float|object|str|complex|long|unicode)[8_]?['` ]"), say: "NumPy took np.${1} away in 1.24, and this code still uses it", try: "write ${1} on its own in its place. If it's a package's code: a newer version of it, or pip install \"numpy<1.24\""},
	{re: rx(`(?:You exceeded your current quota|insufficient_quota)`), say: "the AI service says this account's credit or quota is used up", try: "add credit on its billing page. A ChatGPT subscription doesn't pay for the API. Waiting doesn't help here"},
	{re: rx(`Your credit balance is too low to access the \w+ API`), say: "the AI service says this account has no credit left", try: "add some on its billing page. A chat subscription doesn't pay for the API"},
	{re: rx(`(?i)(?:rate_limit_exceeded|rate_limit_error|RateLimitError|Rate limit reached for)`), say: "the AI service is getting more requests than this account may send", try: "wait and try again, with longer pauses each time. Send fewer at once, or shorter ones"},
	{re: rx(`(?i)(?:invalid x-api-key|Incorrect API key provided|invalid_api_key|API key not valid\. Please pass a valid API key|API_KEY_INVALID)`), say: "the AI service doesn't accept the API key", try: "check that the whole key was copied, that it's for this service, and that it hasn't been deleted. A key already set in the terminal wins over the one in .env"},
	{re: rx(`(?i)(?:The api_key client option must be set either by passing api_key to the client or by setting the (\w+))`), say: "env:${1}"},
	{re: rx(`(?i)(?:context_length_exceeded|This model's maximum context length is (\d+)|prompt is too long: (\d+) tokens > (\d+) maximum|exceeds the available context size)`), say: "the text sent to the model is longer than the model can read at once ${1}", try: "send less: fewer or shorter documents, or only the last part of the conversation. Or use a model with a longer context"},
	{re: rx("(?i)(?:The model `([^`]+)` (?:does not exist|has been deprecated)|model_not_found|not_found_error[^\\n]*model: ([\\w.-]+))"), say: "the AI service has no model called ${1}${2}, or this account can't use it", try: "look at the service's list of models: old ones are taken away"},
	{re: rx(`(?i)model ["']?([\w.:/-]+)["']? not found, try pulling it first|model ['"]([\w.:/-]+)['"] not found`), say: "Ollama runs, but it doesn't have the model ${1}${2} yet", try: "download it: ollama pull ${1}${2}"},
	{re: rx(`(?i)GatedRepoError|Cannot access gated repo|Access to model (\S+) is restricted`), say: "this Hugging Face model is only for people who asked for access", try: "open the model's page, accept its terms, then log in here with a token: hf auth login (or huggingface-cli login), or set HF_TOKEN"},
	{re: rx(`(\S+) is not a local folder and is not a valid model identifier|RepositoryNotFoundError|Repo id must (?:be in the form|use alphanumeric chars)`), say: "Hugging Face has no model called ${1}", try: "check the name: it reads owner/model. A private one needs a token (hf auth login). For a folder of your own, the path has to exist"},
	{re: rx(`does not appear to have a file named ([\w.-]+)`), say: "the model has no file ${1}, so it isn't in the form this library loads", try: "a GGUF or a LoRA adapter needs another loader (llama.cpp, peft). Or choose the model's transformers version"},
	{re: rx("(?:The checkpoint you are trying to load has model type `([^`]+)`|KeyError: '((?:qwen|llama|gemma|mistral|phi)\\w*)')"), say: "the installed transformers is older than this model, and doesn't know its type ${1}${2}", try: "pip install --upgrade transformers"},
	{re: rx(`trust_remote_code=True`), say: "this model comes with code of its own, and the library won't run it without your yes", try: "read that code on the model's page. If you trust it: trust_remote_code=True"},
	{re: rx(`Your system has an unsupported version of sqlite3`), say: "Chroma needs SQLite 3.35 or newer, and this Python has an older one", try: "use a newer Python. Or pip install pysqlite3-binary, and put it in sqlite3's place before importing chromadb"},
	{re: rx(`(?i)(?:Collection expecting embedding with dimension of (\d+), got (\d+)|expected dim:? (\d+), got (\d+)|different vector dimensions (\d+) and (\d+)|expected (\d+) dimensions, not (\d+))`), say: "the vectors have another length than the ones stored: ${1}${3}${5}${7} and ${2}${4}${6}${8}", try: "the embedding model was changed. Use the one the collection was made with, or make the collection again and add everything with the new one"},
	{re: rx(`(?i)ffmpeg(?: was)? not found|Couldn't find ffmpeg|No such file or directory: 'ff(?:mpeg|probe)'`), say: "the program needs ffmpeg, which isn't installed", try: "install it: sudo apt install ffmpeg, brew install ffmpeg, or winget install ffmpeg. The Python package of that name doesn't bring it"},
	{re: rx(`TesseractNotFoundError|tesseract is not installed or it's not in your PATH`), say: "the program needs Tesseract, which reads text in pictures, and it isn't installed", try: "install it: sudo apt install tesseract-ocr, brew install tesseract, or winget install UB-Mannheim.TesseractOCR"},
	{re: rx(`(?s)Resource (?:.\[\d+m)*\w+(?:.\[0m)* not found\.\s+Please use the NLTK Downloader`), say: "NLTK's data has to be downloaded once, and it isn't here", try: "the message above has the line for it: nltk.download(...)"},
	{re: rx(`\[E050\] Can't find model '([^']+)'`), say: "spaCy's model ${1} isn't downloaded", try: "python -m spacy download ${1}"},

	// ---- shared libraries ----
	{re: rx(`ImportError: (libGL\.so\.1|libgthread-2\.0\.so\.0|libglib-2\.0\.so\.0): cannot open shared object`), say: "OpenCV needs the system library ${1}, which isn't here: usual on servers and in containers", try: "pip install opencv-python-headless in place of opencv-python. Or sudo apt install libgl1 libglib2.0-0"},
	{re: rx(`version ` + "[`']" + `(GLIBC(?:XX)?_[\d.]+)' not found`), say: "the program was built on a newer Linux than this one: it needs ${1}", try: "build it here, take an older release of it, or use a newer system. In a Dockerfile, build and run on the same base image"},

	// ---- npm, pnpm, Yarn ----
	{re: rx(`EINTEGRITY`), say: "a downloaded package isn't the one the lock file describes (its integrity check failed)", try: "a broken download is the usual reason: npm cache verify, then install again. If it stays, the lock file is wrong: check that package's entry before you replace it"},
	{re: rx(`ERR_PNPM_OUTDATED_LOCKFILE`), say: "pnpm-lock.yaml doesn't match package.json, and pnpm was told not to change it", try: "run pnpm install (in CI: --no-frozen-lockfile) and commit the new lock file"},
	{re: rx(`ERR_PNPM_WORKSPACE_PKG_NOT_FOUND\s+In (\S+?): "([^"]+?)@workspace:[^"]*"`), say: "${1} uses ${2} from this workspace, and no package here has that name", try: "check the name in that package's own package.json, and that pnpm-workspace.yaml lists its folder"},
	{re: rx(`npm (?:ERR!|error) (?:code )?EUNSUPPORTEDPROTOCOL|Unsupported URL Type "(\w+):"`), say: "npm doesn't know ${1}: versions, which pnpm and Yarn use for packages of the same project", try: "install with the manager the project uses: pnpm-lock.yaml means pnpm, yarn.lock means yarn"},
	{re: rx(`(?s)npm (?:ERR!|error) code E401|npm (?:ERR!|error) code ENEEDAUTH`), say: "the package registry wants a login", try: "npm login, for the registry named above. For a private one, the token goes in ~/.npmrc, not in the project"},
	{re: rx(`(?s)npm (?:ERR!|error) code E403`), say: "the package registry refused: this login may not do that, or the network blocks it", try: "npm whoami shows who you are to it. In a company network, a proxy may refuse packages"},
	{re: rx(`npm (?:ERR!|error) code EJSONPARSE|JSON\.parse Failed to parse JSON data|Failed to parse package\.json`), say: "package.json isn't valid JSON", try: "look at the place named above: a comma after the last item, a missing quote, a comment, or <<<<<<< left from a merge"},
	{re: rx(`npm (?:ERR!|error) code ENOTEMPTY`), say: "npm couldn't tidy up node_modules, because something in it changed while it worked", try: "stop dev servers and editors that use it, delete node_modules, and install again"},
	{re: rx(`npm (?:ERR!|error) (?:cb\(\) never called|Tracker "idealTree" already exists)`), say: "npm itself broke down, not the project", try: "run it in the project's folder (in a Dockerfile: WORKDIR first). Else update npm, and install again"},
	{re: rx(`npm (?:ERR!|error) could not determine executable to run`), say: "npx found the package, but no program in it to run", try: "check the name. Tailwind's program, for one, moved to @tailwindcss/cli in version 4"},
	{re: rx(`This project is configured to use (\w+)|This project's package\.json defines "packageManager": "([^"]+)"`), say: "the project names its package manager in package.json: ${1}${2}", try: "corepack enable makes the right one start by itself. Or use that one by name"},
	{re: rx(`(?s)The lockfile would have been (?:modified|created) by this install, which is explicitly forbidden`), say: "yarn.lock doesn't match package.json, and Yarn was told not to change it", try: "run yarn install on your computer, and commit the new yarn.lock"},
	{re: rx(`Internal Error: ([^\n]+): This package doesn't seem to be present in your lockfile`), say: "yarn.lock doesn't know a package of this project: ${1}", try: "run yarn install, then try again"},
	{re: rx(`(?:The plugin|The package) "?([^"\n]+?)"? requires Node\.js version of ([^\n]+)`), say: "${1} needs another Node.js version: ${2}", try: "install it with nvm, fnm or volta, which can switch for each project"},
	{re: rx(`Unsupported engine|WARN EBADENGINE`), say: "a package asks for another Node.js version than this one", try: "the lines above name the package and what it needs"},
	{re: rx(`corepack[^\n]*(?:Cannot find matching keyid|signature)`), say: "this Corepack is too old to check the package manager's new signature", try: "update it: npm install -g corepack@latest"},

	// ---- files in use ----
	{re: rx(`(?:EBUSY: resource busy or locked|EPERM: operation not permitted), (\w+) '([^']+)'`), say: "${2} is locked: another program has it open", try: "stop the dev server, close editors and terminals in that folder, then try again. On Windows, antivirus and OneDrive do it too: keep projects out of their folders"},
	{re: rx(`ENAMETOOLONG|The filename or extension is too long|Filename too long`), say: "a file's path is too long for the system", try: "move the project to a short folder, like C:\\dev. On Windows, long paths can be turned on too, and in git: git config --global core.longpaths true"},
	{re: rx(`(?:EMFILE: too many open files|Too many open files)`), say: "the program opened more files than the system lets one program have", try: "ulimit -n shows the limit, and ulimit -n 10240 raises it in this terminal. When it's your own code: close files, or open fewer at once"},
	{re: rx(`EAFNOSUPPORT\s+(\S+)`), say: "this machine has IPv6 (or that kind of address) turned off, and the program used ${1}", try: "use 127.0.0.1 in place of localhost or ::1"},
	{re: rx(`EADDRNOTAVAIL[^\n]*?\s(\S+:\d+)`), say: "the program wants to listen on ${1}, and this machine doesn't have that address", try: "use 127.0.0.1, or 0.0.0.0 for every address: often it's a HOST setting"},

	// ---- web frameworks and build tools ----
	{re: rx(`Failed to resolve import "([^"]+)" from "([^"]+)"`), say: "${2} imports ${1}, which Vite can't find", fix: viteImport},
	{re: rx(`(?s)It looks like you're trying to use ` + "`tailwindcss`" + ` directly as a PostCSS plugin`), say: "Tailwind 4 moved its PostCSS plugin to a package of its own", try: "npm install -D @tailwindcss/postcss, and name that in postcss.config in place of tailwindcss. With Vite: @tailwindcss/vite"},
	{re: rx(`Cannot apply unknown utility class:? ` + "`?" + `([\w:/.\[\]-]+)`), say: "Tailwind knows no class ${1}", try: "in version 4, a CSS file that uses @apply needs @reference to the main one, and colours of your own go in @theme"},
	{re: rx(`You're importing a component that needs (?:` + "`?" + `(\w+)` + "`?" + `)`), say: "a server component uses ${1}, which only works in the browser", try: "put \"use client\" at the top of that file"},
	{re: rx(`(?s)Hydration failed because`), say: "the page the server made and the one the browser made aren't the same", try: "look for what differs between them: dates, random numbers, window or localStorage while rendering, or a tag inside one that can't hold it (a div in a p). Move it into useEffect"},
	{re: rx(`Invalid hook call\. Hooks can only be called inside`), say: "a React hook is called outside a component, or there are two copies of React", try: "npm ls react shows the copies: only one should be there. Hooks belong at the top of a component, not in an if or a plain function"},
	{re: rx(`(?:Missing "([^"]+)" (?:specifier|export) in "([^"]+)" package|Package subpath '([^']+)' is not defined by "exports" in)`), say: "the installed version of a package has no ${1}${3} to import", try: "its folders changed between versions: look at its migration notes, or install the version the project was written for"},
	{re: rx(`does not provide an export named '([^']+)'`), say: "the file it's imported from has nothing called ${1}", try: "check the spelling, and whether it's the default export (no { }). For a type in TypeScript: import type"},
	{re: rx(`ReferenceError: (window|document|localStorage|navigator) is not defined`), say: "${1} only exists in the browser, and this code ran on the server or in Node.js", try: "use it only after the page is there: in useEffect or onMounted, or behind typeof window !== \"undefined\""},
	{re: rx(`TypeError: Assignment to constant variable\.`), say: "the code gives a new value to something made with const, which can't change", try: "declare it with let"},
	{re: rx("Unexpected token '?<'?,? (?:in JSON at position 0|\"[^\"\\n]*\"?\\.{0,3} is not valid JSON|\"?<!DOCTYPE)|Unexpected token < in JSON"), say: "the code read an answer as JSON, and it was a web page (it begins with <)", try: "the server sent an error or login page: check the address, and the answer's status, before reading it as JSON"},
	{re: rx(`SyntaxError: Unexpected end of JSON input`), say: "the code read an empty or cut-off text as JSON", try: "print the text first. An answer with status 204, or an empty file, has none"},
	{re: rx(`(?:Converting circular structure to JSON)`), say: "an object that contains itself can't be turned into JSON", try: "send only the fields you need. A request or response object, or a database connection, is the usual one"},
	{re: rx(`RangeError: Maximum call stack size exceeded`), say: "functions kept calling each other until there was no room left", try: "look for one that calls itself with no way to stop: the same line repeats in the lines below"},
	{re: rx(`(?:ERR_HTTP_HEADERS_SENT|Cannot set headers after they are sent to the client)`), say: "the code answered the same request twice", try: "put return before the first res.send or res.json, so nothing after it runs"},
	{re: rx(`(?:PathError|TypeError)[^\n]*: Missing parameter name at (?:index )?\d+`), say: "Express 5 reads a * or a : in a route differently, and can't read this one", try: "write \"/{*splat}\" in place of \"*\" . Or stay on Express 4"},
	{re: rx(`UnhandledPromiseRejection[^\n]*reason "?([^"\n]*)`), say: "a promise failed and nothing handled it: ${1}", try: "put await in a try and catch, or add .catch()"},
	{re: rx(`Error: Cannot find module '?@prisma/client|(?:The requested module|Module) '@prisma/client' (?:does not provide|has no exported member)`), say: "Prisma's client hasn't been made from the schema yet", try: "npx prisma generate"},
	{re: rx(`The datasource property ` + "`url`" + ` is no longer supported in schema files`), say: "Prisma 7 takes the database's address from prisma.config.ts, not from the schema", try: "move it there (npx prisma init shows how), or stay on Prisma 6: npm install prisma@6 @prisma/client@6"},
	{re: rx(`P3009|migrate found failed migrations in the target database`), say: "an earlier Prisma migration failed halfway, and no other runs until that's settled", try: "npx prisma migrate status names it. On your own computer, when the data doesn't matter: npx prisma migrate reset (it deletes the data)"},
	{re: rx(`P3005|The database schema is not empty`), say: "the database already has tables, and Prisma has no record of making them", try: "for a database made another way, tell it so: prisma migrate resolve --applied, and the migration's name (Prisma's docs: baselining)"},
	{re: rx(`(?s)Nest can't resolve dependencies of the (\w+) \(([^)]*)\)`), say: "Nest doesn't know how to make something that ${1} asks for: the ? in (${2})", try: "add it to providers of that module, or export it from its own and list that module in imports"},
	{re: rx(`(?:Playwright Test|Error: )[^\n]*(?:Host system is missing dependencies to run browsers|missing dependencies to run browsers)`), say: "Playwright's browser lacks system libraries", try: "sudo npx playwright install-deps"},
	{re: rx(`Could not find Chrome \(ver\. ([\d.]+)\)|Could not find (?:expected )?browser \((\w+)\) locally`), say: "Puppeteer's browser was never downloaded", try: "npx puppeteer browsers install chrome"},
	{re: rx(`No tests found, exiting with code 1`), say: "there are no tests here, and the test program counts that as a failure", try: "nothing is wrong with the project itself. --passWithNoTests makes it pass"},

	// ---- Django, Flask, FastAPI ----
	{re: rx(`DisallowedHost[^\n]*Invalid HTTP_HOST header: '([^']+)'`), say: "Django doesn't answer to the name ${1}", try: "add it, without the port, to ALLOWED_HOSTS in the settings"},
	{re: rx(`ImproperlyConfigured: Requested setting (\w+), but settings are not configured`), say: "Django code ran without knowing which settings to use", try: "run it through manage.py, or set DJANGO_SETTINGS_MODULE, for example mysite.settings"},
	{re: rx(`ImproperlyConfigured: Set the (\w+) environment variable`), say: "env:${1}"},
	{re: rx(`ImproperlyConfigured: The SECRET_KEY setting must not be empty`), say: "env:SECRET_KEY"},
	{re: rx(`(?:(\w+) not found\. Declare it as envvar or define a default value)`), say: "env:${1}"},
	{re: rx(`Error loading (psycopg2?|MySQLdb|mysqlclient)[^\n]* module`), say: "Django's database driver ${1} isn't installed", try: "PostgreSQL: pip install \"psycopg[binary]\". MySQL: pip install mysqlclient"},
	{re: rx(`InconsistentMigrationHistory: Migration (\S+) is applied before its dependency (\S+)`), say: "the database's record of migrations doesn't fit the project's: ${1} ran, but ${2}, which comes first, didn't", try: "it happens when AUTH_USER_MODEL changes after the first migrate. On your own computer, when the data doesn't matter, start with a new database"},
	{re: rx(`Working outside of application context`), say: "Flask code that needs the app ran without one", try: "put it in: with app.app_context():"},
	{re: rx(`Working outside of request context`), say: "Flask code that needs a request ran while none was being answered", try: "read request and session only inside a route"},
	{re: rx(`jinja2\.exceptions\.TemplateNotFound: (\S+)|TemplateDoesNotExist(?: at \S+)?: (\S+)`), say: "there's no template ${1}${2} where the app looks", try: "Flask looks in templates/ beside the file that makes the app; Django in each app's templates/ and in DIRS"},
	{re: rx(`Error loading ASGI app\. Could not import module "([^"]+)"`), say: "uvicorn can't import ${1}", try: "it's named from the folder you're in: app/main.py is app.main. When the file is there, an import inside it may have failed: python -c \"import ${1}\" shows which"},
	{re: rx(`Error loading ASGI app\. Attribute "([^"]+)" not found in module "([^"]+)"`), say: "${2} has nothing called ${1} for uvicorn to run", try: "name the variable that holds the app: ${2}:its_name. For a function that makes it, add --factory"},
	{re: rx(`Form data requires "python-multipart" to be installed`), say: "FastAPI needs python-multipart to read forms and uploads, and it isn't installed", try: "pip install python-multipart"},
	{re: rx("`?BaseSettings`? has been moved to the `?pydantic-settings`? package"), say: "Pydantic 2 moved BaseSettings to a package of its own", try: "pip install pydantic-settings, and import it from pydantic_settings. Or stay on Pydantic 1: pip install \"pydantic<2\""},
	{re: rx(`(?:PydanticUserError|PydanticImportError)[^\n]*: ([^\n]+)`), say: "the code was written for Pydantic 1, and this is Pydantic 2: ${1}", try: "bump-pydantic rewrites most of it, or stay on version 1: pip install \"pydantic<2\""},
	{re: rx(`sqlalchemy\.exc\.NoSuchModuleError: Can't load plugin: sqlalchemy\.dialects:(\S+)`), say: "SQLAlchemy knows no database called ${1}", try: "check how the address begins. postgres:// is gone since 1.4: write postgresql://"},
	{re: rx(`MissingGreenlet: greenlet_spawn has not been called`), say: "SQLAlchemy's async mode went to the database at a place that doesn't await it", try: "most often a related object was read after the query: load it in the query, with selectinload()"},
	{re: rx(`externally-managed-environment`), say: "this Python belongs to the system, which doesn't let pip change it", try: "make one for the project: python3 -m venv .venv, then .venv/bin/pip install. For a program of its own: pipx install"},
	{re: rx(`attempted relative import with no known parent package`), say: "a file of a package was run on its own, so Python can't tell what the dots in its imports mean", try: "go to the folder above the package, and run it as a module: python -m package.file"},
	{re: rx(`RuntimeError: (?:asyncio\.run\(\) cannot be called from a running event loop|This event loop is already running)`), say: "the code starts an event loop where one already runs, as in a notebook or inside async code", try: "await it there in place of asyncio.run()"},
	{re: rx(`An attempt has been made to start a new process before the\s+current process has finished its bootstrapping phase`), say: "on Windows and macOS each new process loads the file again, and this file starts processes as it loads", try: "put the part that starts things under: if __name__ == \"__main__\":"},
	{re: rx(`_tkinter\.TclError: no display name`), say: "the program opens a window, and there's no screen here for it", try: "for plots, save them: matplotlib.use(\"Agg\") and plt.savefig(). Else xvfb-run -a in front of the command"},
	{re: rx(`missing ScriptRunContext`), say: "a Streamlit app was run with python, so no page opens", try: "streamlit run, and the file's name"},

	// ---- Java, Kotlin, Android ----
	{re: rx(`JAVA_HOME (?:is not set and no 'java' command could be found|is set to an invalid directory: (\S+))`), say: "the build needs Java, and JAVA_HOME doesn't lead to one ${1}", try: "install a JDK (https://adoptium.net), and set JAVA_HOME to its folder"},
	{re: rx(`SDK location not found\. Define a valid SDK location`), say: "Gradle doesn't know where the Android SDK is", try: "set ANDROID_HOME to it, or write sdk.dir= and its folder in local.properties. Android Studio does that when it opens the project"},
	{re: rx(`You have not accepted the license agreements of the following SDK components`), say: "the Android SDK's licences haven't been accepted", try: "read and accept them: sdkmanager --licenses"},
	{re: rx(`release version (\d+) not supported|invalid (?:target|source) release: (\d+)`), say: "the project is for Java ${1}${2}, and this JDK is older than that", try: "install JDK ${1}${2} and point JAVA_HOME at it"},
	{re: rx(`Could not find or load main class (\S+)`), say: "Java found no class ${1} to run", try: "give the class's whole name, with its package, from the folder above the package. A jar needs -jar"},
	{re: rx(`no main manifest attribute, in (\S+)`), say: "${1} doesn't say which class to start", try: "it's a library, or it was packed without its main class. For Spring Boot, take the other jar in target or build/libs, not the -plain one"},
	{re: rx(`gradle-wrapper\.jar|Could not find or load main class org\.gradle\.wrapper\.GradleWrapperMain`), say: "the project came without gradle-wrapper.jar, which gradlew starts", try: "with Gradle installed: gradle wrapper makes it again"},

	// ---- Rust, Go, C, .NET, Ruby, PHP ----
	{re: rx(`error: could not find ` + "`Cargo.toml` in `([^`]+)`"), say: "there's no Cargo.toml in ${1} or above it, so cargo has no project to work on", try: "go to the project's folder first"},
	{re: rx("error: package `([^`]+)` cannot be built because it requires rustc ([\\d.]+)|feature `(edition20\\d\\d)` is required"), say: "this Rust is older than ${1} ${3} needs ${2}", try: "rustup update"},
	{re: rx("set `DATABASE_URL` to use query macros online|`DATABASE_URL` must be set, or `cargo sqlx prepare`"), say: "sqlx checks the SQL against a real database while it compiles, and DATABASE_URL isn't set", try: "start the database, run its migrations (sqlx migrate run) and set DATABASE_URL. Or, with a .sqlx folder in the project: SQLX_OFFLINE=true"},
	{re: rx("(?s)Could not find `protoc`"), say: "the build needs protoc, the Protocol Buffers compiler, and it isn't installed", try: "sudo apt install protobuf-compiler, brew install protobuf, or winget install protobuf"},
	{re: rx(`(?:protoc-gen-([\w-]+): program not found or is not executable)`), say: "protoc needs the plugin protoc-gen-${1}, which isn't on your PATH", try: "for Go: go install google.golang.org/protobuf/cmd/protoc-gen-go@latest (and google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest), with $(go env GOPATH)/bin on your PATH"},
	{re: rx(`(?:The library|library) (libssl\.so\.[\d.]+|libcrypto\.so\.[\d.]+)|error while loading shared libraries: (\S+): cannot open shared object`), say: "the program needs the system library ${1}${2}, which isn't installed", try: "on Debian and Ubuntu, apt-file search, and its name, says which package has it"},
	{re: rx(`Address already in use - bind\(2\) for "([^"]+)" port (\d+)`), say: "port ${2} is already in use", try: "unbotch port ${2} shows by what"},
	{re: rx(`ActiveRecord::PendingMigrationError|Migrations are pending`), say: "the Rails database lacks the newest migrations", try: "bin/rails db:migrate"},
	{re: rx(`ActiveSupport::MessageEncryptor::InvalidMessage|Missing encryption key to decrypt file with`), say: "Rails can't open its encrypted credentials: config/master.key is missing or isn't the right one", try: "get master.key from someone in the project (it's never in git), or set RAILS_MASTER_KEY. For a project that isn't yours: delete the credentials file and make a new one with bin/rails credentials:edit"},
	{re: rx(`No application encryption key has been specified`), say: "Laravel has no APP_KEY yet", try: "php artisan key:generate, after copying .env.example to .env"},
	{re: rx(`(?:Failed to open stream|failed to open stream): No such file or directory in \S+ on line \d+[\s\S]*vendor/autoload\.php|vendor/autoload\.php[^\n]*(?:No such file|Failed opening required)`), say: "the project's PHP packages aren't installed", try: "composer install"},
	{re: rx(`(?:requires|require) (ext-[\w]+) \* -> it is missing from your system`), say: "a PHP package needs the extension ${1}, which isn't installed or turned on", try: "on Debian and Ubuntu: sudo apt install php- and its name without ext-. On Windows, take the ; from its line in php.ini"},
	{re: rx(`Vite manifest not found at: (\S+)`), say: "Laravel's page files haven't been built", try: "npm install, then npm run build, or keep npm run dev running beside it"},
	{re: rx(`You must install or update \.NET to run this application`), say: "the program needs a .NET version that isn't installed", try: "the lines below it name the version: https://dotnet.microsoft.com/download. dotnet --list-runtimes shows those here"},
	{re: rx(`A compatible \.NET SDK was not found\.\s+Requested SDK version: (\S+)`), say: "global.json asks for the .NET SDK ${1}, which isn't installed", try: "install it, or let a newer one do: \"rollForward\": \"latestMajor\" in global.json"},
	{re: rx(`Unable to configure HTTPS endpoint\. No server certificate was specified`), say: "ASP.NET has no certificate for https on this computer", try: "dotnet dev-certs https --trust, or use only http: --urls http://localhost:5000"},

	// ---- anything over a network ----
	{re: rx(`(?i)(?:x509: certificate has expired or is not yet valid|CERT_HAS_EXPIRED|certificate has expired|CERT_NOT_YET_VALID)`), say: "a server's certificate is out of date, or this computer's clock is wrong", try: "check the date here first. If it's right, the server's owner has to renew the certificate"},
	{re: rx(`(?:EPROTO|ERR_SSL_WRONG_VERSION_NUMBER|SSL: WRONG_VERSION_NUMBER|wrong version number|http: server gave HTTP response to HTTPS client|first record does not look like a TLS handshake)`), say: "the program spoke https to a server that answers plain http", try: "write http:// in the address, or turn SSL off in that setting. A proxy setting that begins with https:// does it too"},
	{re: rx(`(?:socket hang up|ECONNRESET|Connection reset by peer|connection reset by peer)`), say: "the other side closed the connection before it was done", try: "look at that server's own output: it may have crashed or still been starting. Over the internet, try again"},
}

// everydayRules reads everyday, for what no language's own rule knows.
func everydayRules(t *Target, r *Result) *checks.Diagnosis {
	for _, s := range everyday {
		if d := s.read(t, r, ""); d != nil {
			d.Cause = strings.TrimRight(strings.Join(strings.Fields(d.Cause), " "), " :")
			return d
		}
	}
	return nil
}

// dockerStep: what failed in a build is in the step's own output, so that is asked about first.
func dockerStep(t *Target, m []string, d *checks.Diagnosis) {
	d.Advise("the lines above from that step say why. To see all of them: docker build --progress=plain --no-cache")
}

// viteImport says whether the import is a file or a package, and whether package.json lists it.
func viteImport(t *Target, m []string, d *checks.Diagnosis) {
	name := m[1]
	switch {
	case strings.HasPrefix(name, ".") || strings.HasPrefix(name, "/"):
		d.Advise("it's a file: check the path, its capitals and its ending. Linux tells Header from header")
	case strings.HasPrefix(name, "@/") || strings.HasPrefix(name, "~"):
		d.Advise("it's a short name (alias) for a folder: set it in vite.config under resolve.alias, and in tsconfig's paths")
	default:
		pkg := strings.Join(strings.SplitN(name, "/", 3)[:min(2, strings.Count(name, "/")+1)], "/")
		if !strings.HasPrefix(name, "@") {
			pkg, _, _ = strings.Cut(name, "/")
		}
		p, _ := checks.ReadPkg()
		if p != nil && (p.Dependencies[pkg] != "" || p.DevDependencies[pkg] != "") {
			d.Check("package.json lists %s", pkg)
			d.Advise("install the project's packages: %s install", checks.NpmTool())
		} else {
			d.Advise("if %s is the package you mean, add it: %s add %s", pkg, checks.NpmTool(), pkg)
		}
	}
}
