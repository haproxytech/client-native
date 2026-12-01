/*
Copyright 2019 HAProxy Technologies

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package types

// Enabled is used by parsers Daemon, MasterWorker, ExternalCheck, NoSplice, CompressionOffload
//
//generate:type:Daemon
//name:daemon
//create:type:bool
//test:ok:daemon
//test:ok:daemon # comment
//generate:type:MasterWorker
//name:master-worker
//create:type:bool
//test:ok:master-worker
//test:ok:master-worker # comment
//generate:type:ExternalCheck
//name:external-check
//create:type:bool
//test:ok:external-check
//test:ok:external-check # comment
//generate:type:NoSplice
//name:nosplice
//create:type:bool
//test:ok:nosplice
//test:ok:nosplice # comment
//generate:type:CompressionOffload
//name:compression offload
//create:type:bool
//test:ok:compression offload
//test:ok:compression offload # comment
type Enabled struct {
	Comment string
}

// Int64 is used by parsers MaxConn, NbProc, NbThread
//
//generate:type:MaxConn
//name:maxconn
//test:ok:maxconn 10000
//test:ok:maxconn 10000 # comment
//test:fail:maxconn
//generate:type:NbProc
//name:nbproc
//test:ok:nbproc 4
//test:ok:nbproc 4 # comment
//test:fail:nbproc
//generate:type:NbThread
//name:nbthread
//test:ok:nbthread 4
//test:ok:nbthread 4 # comment
//test:fail:nbthread
//generate:type:StatsMaxconn
//name:stats maxconn
//test:ok:stats maxconn 10
//test:fail:stats
//test:fail:maxconn
//test:fail:stats maxconn
//test:fail:stats maxconn string
//generate:type:MaxThreadsPerGroup
//name:max-threads-per-group
//test:ok:max-threads-per-group 32
//test:fail:max-threads-per-group
//test:fail:max-threads-per-group string
type Int64C struct {
	Value   int64
	Comment string
}

// String is used by parsers Mode, DefaultBackend, SimpleTimeTwoWords, StatsTimeout, CompressionDirection, CompressionAlgoReq, DecompressionModeReq, DecompressionModeRes, CPUPolicy, HashPreserveAffinity
//
//generate:type:Mode
//name:mode
//test:ok:mode tcp
//test:ok:mode http
//test:ok:mode tcp # comment
//test:fail:mode
//generate:type:DefaultBackend
//name:default_backend
//test:ok:default_backend http
//test:fail:default_backend
//generate:type:StatsTimeout
//name:stats timeout
//test:ok:stats timeout 4
//test:ok:stats timeout 4 # comment
//test:fail:stats timeout
//test:fail:stats
//test:fail:timeout
//generate:type:StatsCalculateMaxCounters
//name:stats calculate-max-counters
//test:ok:stats calculate-max-counters on
//test:ok:stats calculate-max-counters off
//test:fail:stats calculate-max-counters
//test:fail:stats calculate-max-counters bogus
//generate:type:LogSendHostName
//name:log-send-hostname
//test:ok:log-send-hostname
//test:ok:log-send-hostname something
//generate:type:TuneDefaultsPurge
//name:tune.defaults.purge
//test:ok:tune.defaults.purge
//test:ok:tune.defaults.purge all
//test:ok:tune.defaults.purge proxies,servers # comment
//test:fail:tune.defaults.purge proxies servers
//generate:type:CompressionDirection
//name:compression direction
//test:ok:compression direction both
//test:fail:compression direction
//generate:type:CompressionAlgoReq
//name:compression algo-req
//test:ok:compression algo-req gzip
//test:fail:compression algo-req
//generate:type:DecompressionModeReq
//name:decompression mode-req
//test:ok:decompression mode-req auto
//test:ok:decompression mode-req none # comment
//test:fail:decompression mode-req
//test:fail:decompression mode-req auto always
//generate:type:DecompressionModeRes
//name:decompression mode-res
//test:ok:decompression mode-res always
//test:fail:decompression mode-res
//test:fail:decompression mode-res auto always
//generate:type:CPUPolicy
//name:cpu-policy
//test:ok:cpu-policy none
//test:ok:cpu-policy efficiency
//test:ok:cpu-policy first-usable-node
//test:ok:cpu-policy group-by-2-ccx
//test:ok:cpu-policy group-by-2-clusters
//test:ok:cpu-policy group-by-3-ccx
//test:ok:cpu-policy group-by-3-clusters
//test:ok:cpu-policy group-by-4-ccx
//test:ok:cpu-policy group-by-4-cluster
//test:ok:cpu-policy group-by-ccx
//test:ok:cpu-policy group-by-cluster
//test:ok:cpu-policy performance
//test:ok:cpu-policy resource
//test:ko:cpu-policy
//test:ko:cpu-policy notvalid
//generate:type:HashPreserveAffinity
//name:hash-preserve-affinity
//test:ok:hash-preserve-affinity always
//test:ok:hash-preserve-affinity maxconn # comment
//test:ok:hash-preserve-affinity maxqueue
//test:fail:hash-preserve-affinity
//test:fail:hash-preserve-affinity notvalid
//generate:type:CompressionMinsizeReq
//name:compression minsize-req
//test:ok:compression minsize-req 10k
//test:ok:compression minsize-req 10
//test:fail:compression minsize-req
//generate:type:CompressionMinsizeRes
//name:compression minsize-res
//test:ok:compression minsize-res 10k
//test:ok:compression minsize-res 10
//test:fail:compression minsize-res
//generate:type:FilterAPI
//name:filter-api
//sections:global
//test:ok:filter-api default
//test:ok:filter-api downgrade-to-legacy
//test:fail:filter-api
//test:fail:filter-api bogus
//test:fail:filter-api default extra
type StringC struct {
	Value   string
	Comment string
}

// StringSliceC is used by ConfigSnippet, CompressionAlgo, CompressionType, CompressionTypeReq, CompressionTypeRes, CompressionAlgoRes, DecompressionAlgoReq, DecompressionAlgoRes
//
//generate:type:ConfigSnippet
//name:config-snippet
//test:ok:###_config-snippet_### BEGIN\n  tune.ssl.default-dh-param 2048\n  tune.bufsize 32768\n  ###_config-snippet_### END
//test:fail:tune.ssl.default-dh-param 2048\ntune.bufsize 32768
//generate:type:CompressionAlgo
//name:compression algo
//test:ok:compression algo identity
//test:ok:compression algo identity raw-deflate
//test:fail:compression algo
//generate:type:CompressionType
//name:compression type
//test:ok:compression type text/plain
//test:ok:compression type text/plain application/json
//test:fail:compression type
//generate:type:CompressionTypeReq
//name:compression type-req
//test:ok:compression type-req text/plain
//test:ok:compression type-req text/plain application/json
//test:fail:compression type-req
//generate:type:CompressionTypeRes
//name:compression type-res
//test:ok:compression type-res text/plain
//test:ok:compression type-res text/plain application/json
//test:fail:compression type-res
//generate:type:CompressionAlgoRes
//name:compression algo-res
//test:ok:compression algo-res gzip raw-deflate
//test:fail:compression algo-res
//generate:type:DecompressionAlgoReq
//name:decompression algo-req
//test:ok:decompression algo-req gzip
//test:ok:decompression algo-req gzip deflate raw-deflate
//test:fail:decompression algo-req
//generate:type:DecompressionAlgoRes
//name:decompression algo-res
//test:ok:decompression algo-res uslz-auto
//test:ok:decompression algo-res deflate gzip # comment
//test:fail:decompression algo-res
type StringSliceC struct {
	Value   []string
	Comment string
}

// StringKeyValueC is a simple key value, for example environment variables.
type StringKeyValueC struct {
	Key     string
	Value   string
	Comment string
}

// Filters are not here, see parsers/filters
// ==============================================================================
